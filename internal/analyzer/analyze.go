package analyzer

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"

	"chain-lens/internal/address"
	lcrypto "chain-lens/internal/crypto"
	"chain-lens/internal/parser"
	"chain-lens/internal/script"
	"chain-lens/internal/types"
)

// AnalyzeFixture reads a fixture file and produces the analysis result
func AnalyzeFixture(fixturePath string) (*types.AnalysisResult, error) {
	data, err := os.ReadFile(fixturePath)
	if err != nil {
		return nil, fmt.Errorf("reading fixture: %w", err)
	}

	var fixture types.Fixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		return nil, fmt.Errorf("parsing fixture JSON: %w", err)
	}

	return AnalyzeTransaction(fixture)
}

// AnalyzeTransaction analyzes a single transaction from fixture data
func AnalyzeTransaction(fixture types.Fixture) (*types.AnalysisResult, error) {
	// Parse raw transaction
	tx, legacySer, fullSer, err := parser.ParseTransaction(fixture.RawTx)
	if err != nil {
		return nil, fmt.Errorf("parsing transaction: %w", err)
	}

	// Match prevouts to inputs
	prevoutMap := make(map[string]types.FixturePrevout)
	for _, p := range fixture.Prevouts {
		key := fmt.Sprintf("%s:%d", p.Txid, p.Vout)
		if _, exists := prevoutMap[key]; exists {
			return nil, fmt.Errorf("duplicate prevout: %s", key)
		}
		prevoutMap[key] = p
	}

	// Build vin reports and compute total input sats
	var totalInputSats int64
	vinReports := make([]types.VinReport, len(tx.Inputs))
	rbfSignaling := false

	for i, input := range tx.Inputs {
		// Get txid as display string (reversed hex)
		txidHex := hex.EncodeToString(lcrypto.ReverseBytes(input.Txid[:]))
		key := fmt.Sprintf("%s:%d", txidHex, input.Vout)

		prevout, ok := prevoutMap[key]
		if !ok {
			return nil, fmt.Errorf("missing prevout for input %d: %s", i, key)
		}
		delete(prevoutMap, key) // Track that we used it

		totalInputSats += prevout.ValueSats

		// RBF: any input with sequence < 0xFFFFFFFE
		if input.Sequence < 0xFFFFFFFE {
			rbfSignaling = true
		}

		// Classify input
		inputType := script.ClassifyInput(prevout.ScriptPubKeyHex, input.ScriptSig, tx.Witnesses[i])

		// Get address from prevout scriptPubKey
		inputAddr := address.DeriveAddress(prevout.ScriptPubKeyHex)

		// Witness as hex strings
		witnessHex := make([]string, len(tx.Witnesses[i]))
		for j, w := range tx.Witnesses[i] {
			witnessHex[j] = hex.EncodeToString(w)
		}

		// Script ASM
		scriptAsm := script.Disassemble(input.ScriptSig)

		// Relative timelock (BIP68)
		relTimelock := computeRelativeTimelock(input.Sequence, tx.Version)

		vinReport := types.VinReport{
			Txid:         txidHex,
			Vout:         input.Vout,
			Sequence:     input.Sequence,
			ScriptSigHex: hex.EncodeToString(input.ScriptSig),
			ScriptAsm:    scriptAsm,
			Witness:      witnessHex,
			ScriptType:   inputType,
			Address:      inputAddr,
			Prevout: types.Prevout{
				ValueSats:       prevout.ValueSats,
				ScriptPubKeyHex: prevout.ScriptPubKeyHex,
			},
			RelativeTimelock: relTimelock,
		}

		// witness_script_asm for p2wsh and p2sh-p2wsh
		if (inputType == "p2wsh" || inputType == "p2sh-p2wsh") && len(tx.Witnesses[i]) > 0 {
			witnessScript := tx.Witnesses[i][len(tx.Witnesses[i])-1]
			wsAsm := script.Disassemble(witnessScript)
			vinReport.WitnessScriptAsm = &wsAsm
		}

		vinReports[i] = vinReport
	}

	// Check for unused prevouts
	if len(prevoutMap) > 0 {
		return nil, fmt.Errorf("prevout does not match any input")
	}

	// Build vout reports and compute total output sats
	var totalOutputSats int64
	voutReports := make([]types.VoutReport, len(tx.Outputs))

	for i, output := range tx.Outputs {
		totalOutputSats += output.Value

		scriptHex := hex.EncodeToString(output.ScriptPubKey)
		outputType := script.ClassifyOutput(output.ScriptPubKey)
		outputAddr := address.DeriveAddressFromBytes(output.ScriptPubKey)
		scriptAsm := script.Disassemble(output.ScriptPubKey)

		voutReport := types.VoutReport{
			N:               i,
			ValueSats:       output.Value,
			ScriptPubKeyHex: scriptHex,
			ScriptAsm:       scriptAsm,
			ScriptType:      outputType,
			Address:         outputAddr,
		}

		// OP_RETURN extra fields
		if outputType == "op_return" {
			dataHex, dataUTF8, protocol := script.DecodeOpReturn(output.ScriptPubKey)
			voutReport.OpReturnDataHex = &dataHex
			voutReport.OpReturnDataUTF8 = dataUTF8
			voutReport.OpReturnProtocol = &protocol
		}

		voutReports[i] = voutReport
	}

	// Compute fees
	feeSats := totalInputSats - totalOutputSats
	if feeSats < 0 {
		return nil, fmt.Errorf("negative fee: inputs=%d, outputs=%d", totalInputSats, totalOutputSats)
	}

	// Compute weight and vbytes
	weight := tx.NonWitnessBytes*4 + tx.WitnessBytes
	vbytes := int(math.Ceil(float64(weight) / 4.0))

	// Fee rate
	feeRate := 0.0
	if vbytes > 0 {
		feeRate = math.Round(float64(feeSats)/float64(vbytes)*100) / 100
	}

	// Compute txid
	txid := lcrypto.TxID(legacySer)

	// Compute wtxid
	var wtxid *string
	if tx.IsSegwit {
		w := lcrypto.WTxID(fullSer)
		wtxid = &w
	}

	// Locktime classification
	locktimeType := "none"
	if tx.Locktime > 0 {
		if tx.Locktime < 500000000 {
			locktimeType = "block_height"
		} else {
			locktimeType = "unix_timestamp"
		}
	}

	// SegWit savings
	var segwitSavings *types.SegwitSavings
	if tx.IsSegwit {
		weightIfLegacy := tx.TotalBytes * 4
		savingsPct := 0.0
		if weightIfLegacy > 0 {
			savingsPct = math.Round((1.0-float64(weight)/float64(weightIfLegacy))*10000) / 100
		}
		segwitSavings = &types.SegwitSavings{
			WitnessBytes:    tx.WitnessBytes,
			NonWitnessBytes: tx.NonWitnessBytes,
			TotalBytes:      tx.TotalBytes,
			WeightActual:    weight,
			WeightIfLegacy:  weightIfLegacy,
			SavingsPct:      savingsPct,
		}
	}

	// Warnings
	var warnings []types.Warning

	if feeSats > 1000000 || feeRate > 200 {
		warnings = append(warnings, types.Warning{Code: "HIGH_FEE"})
	}

	for _, v := range voutReports {
		if v.ScriptType != "op_return" && v.ValueSats < 546 {
			warnings = append(warnings, types.Warning{Code: "DUST_OUTPUT"})
			break
		}
	}

	for _, v := range voutReports {
		if v.ScriptType == "unknown" {
			warnings = append(warnings, types.Warning{Code: "UNKNOWN_OUTPUT_SCRIPT"})
			break
		}
	}

	if rbfSignaling {
		warnings = append(warnings, types.Warning{Code: "RBF_SIGNALING"})
	}

	if len(warnings) == 0 {
		warnings = []types.Warning{}
	}

	result := &types.AnalysisResult{
		OK:              true,
		Network:         fixture.Network,
		Segwit:          tx.IsSegwit,
		Txid:            txid,
		Wtxid:           wtxid,
		Version:         tx.Version,
		Locktime:        tx.Locktime,
		SizeBytes:       tx.TotalBytes,
		Weight:          weight,
		Vbytes:          vbytes,
		TotalInputSats:  totalInputSats,
		TotalOutputSats: totalOutputSats,
		FeeSats:         feeSats,
		FeeRateSatVb:    feeRate,
		RbfSignaling:    rbfSignaling,
		LocktimeType:    locktimeType,
		LocktimeValue:   tx.Locktime,
		SegwitSavings:   segwitSavings,
		Vin:             vinReports,
		Vout:            voutReports,
		Warnings:        warnings,
	}

	return result, nil
}

// computeRelativeTimelock computes BIP68 relative timelock for an input
func computeRelativeTimelock(sequence uint32, txVersion uint32) types.RelativeTimelock {
	// BIP68 only applies if tx version >= 2
	if txVersion < 2 {
		return types.RelativeTimelock{Enabled: false}
	}

	// Bit 31: disable flag
	if sequence&(1<<31) != 0 {
		return types.RelativeTimelock{Enabled: false}
	}

	// If sequence is 0xFFFFFFFE or 0xFFFFFFFF, no relative timelock
	if sequence >= 0xFFFFFFFE {
		return types.RelativeTimelock{Enabled: false}
	}

	// Bit 22: type flag (0 = blocks, 1 = time)
	if sequence&(1<<22) != 0 {
		// Time-based: value * 512 seconds
		value := int(sequence&0xFFFF) * 512
		return types.RelativeTimelock{
			Enabled: true,
			Type:    "time",
			Value:   value,
		}
	}

	// Block-based
	value := int(sequence & 0xFFFF)
	return types.RelativeTimelock{
		Enabled: true,
		Type:    "blocks",
		Value:   value,
	}
}
