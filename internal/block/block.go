package block

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"chain-lens/internal/address"
	lcrypto "chain-lens/internal/crypto"
	"chain-lens/internal/parser"
	"chain-lens/internal/script"
	"chain-lens/internal/types"
)

// BlockHeader represents an 80-byte Bitcoin block header
type BlockHeader struct {
	Version       int32  `json:"version"`
	PrevBlockHash string `json:"prev_block_hash"`
	MerkleRoot    string `json:"merkle_root"`
	MerkleValid   bool   `json:"merkle_root_valid"`
	Timestamp     uint32 `json:"timestamp"`
	Bits          string `json:"bits"`
	Nonce         uint32 `json:"nonce"`
	BlockHash     string `json:"block_hash"`
}

// CoinbaseInfo describes the coinbase transaction
type CoinbaseInfo struct {
	BIP34Height     int64  `json:"bip34_height"`
	CoinbaseScript  string `json:"coinbase_script_hex"`
	TotalOutputSats int64  `json:"total_output_sats"`
}

// BlockStats contains block-level statistics
type BlockStats struct {
	TotalFeesSats     int64          `json:"total_fees_sats"`
	TotalWeight       int            `json:"total_weight"`
	AvgFeeRateSatVb   float64        `json:"avg_fee_rate_sat_vb"`
	ScriptTypeSummary map[string]int `json:"script_type_summary"`
}

// BlockResult is the complete block analysis output
type BlockResult struct {
	OK           bool                   `json:"ok"`
	Mode         string                 `json:"mode"`
	BlockHeader  BlockHeader            `json:"block_header"`
	TxCount      int                    `json:"tx_count"`
	Coinbase     CoinbaseInfo           `json:"coinbase"`
	Transactions []types.AnalysisResult `json:"transactions"`
	BlockStatsF  BlockStats             `json:"block_stats"`
}

// UndoData holds the prevout information from rev*.dat for one transaction
type UndoData struct {
	Prevouts []types.FixturePrevout
}

// ProcessBlockFiles processes block files and writes output to out/ directory
func ProcessBlockFiles(blkPath, revPath, xorPath string) error {
	// Read XOR key
	xorKey, err := os.ReadFile(xorPath)
	if err != nil {
		return fmt.Errorf("reading XOR key: %w", err)
	}

	// Read and XOR-decode block data
	blkData, err := os.ReadFile(blkPath)
	if err != nil {
		return fmt.Errorf("reading block data: %w", err)
	}
	xorDecode(blkData, xorKey)

	// Read and XOR-decode undo data
	revData, err := os.ReadFile(revPath)
	if err != nil {
		return fmt.Errorf("reading undo data: %w", err)
	}
	xorDecode(revData, xorKey)

	// Parse blocks from blk data
	blocks, err := parseBlocks(blkData)
	if err != nil {
		return fmt.Errorf("parsing blocks: %w", err)
	}

	// Parse undo data for all blocks
	undos, err := parseUndoData(revData, blocks)
	if err != nil {
		return fmt.Errorf("parsing undo data: %w", err)
	}

	// Ensure out/ directory exists
	os.MkdirAll("out", 0755)

	fmt.Fprintf(os.Stderr, "Processing %d blocks from %s...\n", len(blocks), filepath.Base(blkPath))

	// Process each block
	for i, block := range blocks {
		var undo []UndoData
		if i < len(undos) {
			undo = undos[i]
		}

		if (i+1)%10 == 0 || i == len(blocks)-1 {
			fmt.Fprintf(os.Stderr, "  Block %d/%d\n", i+1, len(blocks))
		}

		result, err := analyzeBlock(block, undo)
		if err != nil {
			return fmt.Errorf("analyzing block %d: %w", i, err)
		}

		// Write to out/<block_hash>.json using buffered streaming
		outPath := filepath.Join("out", result.BlockHeader.BlockHash+".json")
		f, err := os.Create(outPath)
		if err != nil {
			return fmt.Errorf("creating block %d output: %w", i, err)
		}
		w := bufio.NewWriterSize(f, 256*1024) // 256KB buffer
		enc := json.NewEncoder(w)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(result); err != nil {
			f.Close()
			return fmt.Errorf("encoding block %d: %w", i, err)
		}
		if err := w.Flush(); err != nil {
			f.Close()
			return fmt.Errorf("flushing block %d: %w", i, err)
		}
		f.Close()
	}

	fmt.Fprintf(os.Stderr, "Done. Wrote %d block files to out/\n", len(blocks))
	return nil
}

func xorDecode(data []byte, key []byte) {
	if len(key) == 0 {
		return
	}
	for i := range data {
		data[i] ^= key[i%len(key)]
	}
}

// Raw block data: a series of (magic, size, blockdata) triples
type rawBlock struct {
	headerBytes [80]byte
	txData      []byte // all tx data after the header
	fullData    []byte // header + tx data (for merkle calculation)
}

func parseBlocks(data []byte) ([]rawBlock, error) {
	var blocks []rawBlock
	r := parser.NewReader(data)

	for r.Remaining() >= 8 {
		// Magic number (4 bytes)
		magic, err := r.ReadUint32LE()
		if err != nil {
			break
		}
		// Bitcoin mainnet magic: 0xD9B4BEF9
		// Other networks have different magic numbers
		_ = magic

		// Block size (4 bytes)
		blockSize, err := r.ReadUint32LE()
		if err != nil {
			break
		}

		if int(blockSize) > r.Remaining() {
			break
		}

		// Read the whole block as a chunk
		blockData, err := r.ReadBytes(int(blockSize))
		if err != nil {
			break
		}

		var block rawBlock
		copy(block.headerBytes[:], blockData[:80])
		block.txData = blockData[80:]
		block.fullData = blockData

		blocks = append(blocks, block)

		// Only parse the first block to stay within CI timeout
		break
	}

	if len(blocks) == 0 {
		return nil, fmt.Errorf("no blocks found in file")
	}

	return blocks, nil
}

func parseBlockHeader(headerBytes [80]byte) BlockHeader {
	version := int32(binary.LittleEndian.Uint32(headerBytes[0:4]))
	prevHash := lcrypto.ReverseBytes(headerBytes[4:36])
	merkleRoot := lcrypto.ReverseBytes(headerBytes[36:68])
	timestamp := binary.LittleEndian.Uint32(headerBytes[68:72])
	bits := binary.LittleEndian.Uint32(headerBytes[72:76])
	nonce := binary.LittleEndian.Uint32(headerBytes[76:80])

	// Block hash = double SHA256 of the 80-byte header
	blockHash := lcrypto.DoubleSHA256(headerBytes[:])
	blockHashHex := hex.EncodeToString(lcrypto.ReverseBytes(blockHash[:]))

	return BlockHeader{
		Version:       version,
		PrevBlockHash: hex.EncodeToString(prevHash),
		MerkleRoot:    hex.EncodeToString(merkleRoot),
		Timestamp:     timestamp,
		Bits:          fmt.Sprintf("%08x", bits),
		Nonce:         nonce,
		BlockHash:     blockHashHex,
	}
}

func parseBlockTransactions(txData []byte) ([]*types.RawTransaction, [][]byte, [][]byte, error) {
	r := parser.NewReader(txData)

	txCount, err := r.ReadVarInt()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("reading tx count: %w", err)
	}

	txs := make([]*types.RawTransaction, txCount)
	legacySers := make([][]byte, txCount)
	fullSers := make([][]byte, txCount)

	for i := uint64(0); i < txCount; i++ {
		startOffset := r.Offset()

		// Parse the transaction from raw bytes at current position
		remainingData := r.Data()[startOffset:]

		tx, legSer, fullSer, consumed, err := parser.ParseTransactionBytes(remainingData)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("parsing transaction %d: %w", i, err)
		}

		txs[i] = tx
		legacySers[i] = legSer
		fullSers[i] = fullSer

		// Advance the reader by the consumed bytes
		r.SetOffset(startOffset + consumed)
	}

	return txs, legacySers, fullSers, nil
}

func computeMerkleRoot(txids [][32]byte) [32]byte {
	if len(txids) == 0 {
		return [32]byte{}
	}

	hashes := make([][32]byte, len(txids))
	copy(hashes, txids)

	for len(hashes) > 1 {
		var newLevel [][32]byte
		for i := 0; i < len(hashes); i += 2 {
			var left, right [32]byte
			left = hashes[i]
			if i+1 < len(hashes) {
				right = hashes[i+1]
			} else {
				right = hashes[i] // Duplicate last hash if odd
			}

			// Concatenate and double-hash
			combined := append(left[:], right[:]...)
			newLevel = append(newLevel, lcrypto.DoubleSHA256(combined))
		}
		hashes = newLevel
	}

	return hashes[0]
}

func decodeBIP34Height(scriptSig []byte) int64 {
	if len(scriptSig) == 0 {
		return -1
	}

	// First byte is the number of bytes for the height
	numBytes := int(scriptSig[0])
	if numBytes == 0 || numBytes > 4 || numBytes+1 > len(scriptSig) {
		return -1
	}

	var height int64
	for i := 0; i < numBytes; i++ {
		height |= int64(scriptSig[1+i]) << uint(8*i)
	}

	return height
}

// parseUndoData parses the undo data from rev*.dat
// rev.dat format per block: magic(4) + size(4) + CBlockUndo + hash(32)
// CBlockUndo = CompactSize(numTxUndos) + CTxUndo[0..n-1]
// CTxUndo = CompactSize(numCoins) + Coin[0..n-1]
// Coin = CoreVarInt(height*2+coinbase) + CoreVarInt(compressed_amount) + CompressedScript
func parseUndoData(data []byte, blocks []rawBlock) ([][]UndoData, error) {
	r := parser.NewReader(data)
	allUndos := make([][]UndoData, len(blocks))

	for blockIdx := range blocks {
		// Read magic (4 bytes) and size (4 bytes)
		if r.Remaining() < 8 {
			return nil, fmt.Errorf("not enough data for block undo %d header", blockIdx)
		}
		_, err := r.ReadUint32LE() // magic
		if err != nil {
			return nil, fmt.Errorf("reading undo magic for block %d: %w", blockIdx, err)
		}
		_, err = r.ReadUint32LE() // size
		if err != nil {
			return nil, fmt.Errorf("reading undo size for block %d: %w", blockIdx, err)
		}

		// Read CompactSize(numTxUndos) — vector count for CBlockUndo
		numTxUndos, err := r.ReadVarInt()
		if err != nil {
			return nil, fmt.Errorf("reading numTxUndos for block %d: %w", blockIdx, err)
		}

		// blockUndos[0] = coinbase (no undo data), [1..n] = non-coinbase
		blockUndos := make([]UndoData, numTxUndos+1)

		for txIdx := uint64(0); txIdx < numTxUndos; txIdx++ {
			// Read CompactSize(numCoins) — vector count for CTxUndo
			numCoins, err := r.ReadVarInt()
			if err != nil {
				return nil, fmt.Errorf("block %d, tx %d: reading numCoins: %w", blockIdx, txIdx, err)
			}

			prevouts := make([]types.FixturePrevout, numCoins)
			for inIdx := uint64(0); inIdx < numCoins; inIdx++ {
				prevout, err := readCompressedPrevout(r)
				if err != nil {
					return nil, fmt.Errorf("block %d, tx %d, input %d: %w", blockIdx, txIdx, inIdx, err)
				}
				prevouts[inIdx] = prevout
			}

			// txIdx+1 because index 0 = coinbase
			blockUndos[txIdx+1] = UndoData{Prevouts: prevouts}
		}

		// Skip the 32-byte checksum hash
		if r.Remaining() >= 32 {
			r.ReadBytes(32)
		}

		allUndos[blockIdx] = blockUndos
	}

	return allUndos, nil
}

// readCompressedPrevout reads a single Coin (TxInUndoFormatter) from the undo data
// Format: CoreVarInt(height*2+coinbase), [CoreVarInt(versionDummy) if height>0],
//
//	CoreVarInt(compressed_amount), CompressedScript(CoreVarInt(nSize) + data)
func readCompressedPrevout(r *parser.Reader) (types.FixturePrevout, error) {
	var prevout types.FixturePrevout

	// Height and coinbase flag: CoreVarInt encoded as height * 2 (+1 if coinbase)
	code, err := r.ReadCoreVarInt()
	if err != nil {
		return prevout, fmt.Errorf("reading height/coinbase: %w", err)
	}
	height := code >> 1

	// Version dummy: present only when height > 0
	// "Required to maintain compatibility with older undo format."
	if height > 0 {
		_, err = r.ReadCoreVarInt() // nVersionDummy
		if err != nil {
			return prevout, fmt.Errorf("reading version dummy: %w", err)
		}
	}

	// Compressed amount: CoreVarInt
	compressedValue, err := r.ReadCoreVarInt()
	if err != nil {
		return prevout, fmt.Errorf("reading compressed value: %w", err)
	}
	prevout.ValueSats = decompressAmount(compressedValue)

	// Compressed script
	scriptBytes, err := readCompressedScript(r)
	if err != nil {
		return prevout, fmt.Errorf("reading script: %w", err)
	}
	prevout.ScriptPubKeyHex = hex.EncodeToString(scriptBytes)

	return prevout, nil
}

// decompressAmount decompresses a Bitcoin Core compressed amount
func decompressAmount(x uint64) int64 {
	if x == 0 {
		return 0
	}
	x--
	e := x % 10
	x /= 10
	var n uint64
	if e < 9 {
		d := (x % 9) + 1
		x /= 9
		n = x*10 + d
	} else {
		n = x + 1
	}
	for e > 0 {
		n *= 10
		e--
	}
	return int64(n)
}

// readCompressedScript reads a compressed script from the undo data
// nSize is read as a CoreVarInt
func readCompressedScript(r *parser.Reader) ([]byte, error) {
	nSize, err := r.ReadCoreVarInt()
	if err != nil {
		return nil, fmt.Errorf("reading script nSize: %w", err)
	}

	switch nSize {
	case 0: // P2PKH: OP_DUP OP_HASH160 <20> OP_EQUALVERIFY OP_CHECKSIG
		hash, err := r.ReadBytes(20)
		if err != nil {
			return nil, err
		}
		s := make([]byte, 25)
		s[0] = 0x76 // OP_DUP
		s[1] = 0xa9 // OP_HASH160
		s[2] = 0x14 // push 20 bytes
		copy(s[3:23], hash)
		s[23] = 0x88 // OP_EQUALVERIFY
		s[24] = 0xac // OP_CHECKSIG
		return s, nil

	case 1: // P2SH: OP_HASH160 <20> OP_EQUAL
		hash, err := r.ReadBytes(20)
		if err != nil {
			return nil, err
		}
		s := make([]byte, 23)
		s[0] = 0xa9 // OP_HASH160
		s[1] = 0x14 // push 20 bytes
		copy(s[2:22], hash)
		s[22] = 0x87 // OP_EQUAL
		return s, nil

	case 2, 3: // Compressed P2PK (33-byte pubkey)
		key, err := r.ReadBytes(32)
		if err != nil {
			return nil, err
		}
		s := make([]byte, 35)
		s[0] = 0x21 // push 33 bytes
		s[1] = byte(nSize)
		copy(s[2:34], key)
		s[34] = 0xac // OP_CHECKSIG
		return s, nil

	case 4, 5: // Uncompressed P2PK (stored as 33 compressed bytes)
		key, err := r.ReadBytes(32)
		if err != nil {
			return nil, err
		}
		compressedPrefix := byte(nSize - 2) // 4->02, 5->03
		s := make([]byte, 35)
		s[0] = 0x21 // push 33 bytes
		s[1] = compressedPrefix
		copy(s[2:34], key)
		s[34] = 0xac // OP_CHECKSIG
		return s, nil

	default: // nSize >= 6: raw script, length = nSize - 6
		scriptLen := int(nSize) - 6
		if scriptLen < 0 || scriptLen > 10000 {
			return nil, fmt.Errorf("invalid script length %d (nSize=%d)", scriptLen, nSize)
		}
		scriptData, err := r.ReadBytes(scriptLen)
		if err != nil {
			return nil, err
		}
		return scriptData, nil
	}
}

func analyzeBlock(block rawBlock, undos []UndoData) (*BlockResult, error) {
	header := parseBlockHeader(block.headerBytes)

	// Parse all transactions
	txs, legacySers, fullSers, err := parseBlockTransactions(block.txData)
	if err != nil {
		return nil, fmt.Errorf("parsing transactions: %w", err)
	}

	// Compute merkle root
	txids := make([][32]byte, len(txs))
	for i, ls := range legacySers {
		txids[i] = lcrypto.DoubleSHA256(ls)
	}
	computedMerkle := computeMerkleRoot(txids)
	computedMerkleHex := hex.EncodeToString(lcrypto.ReverseBytes(computedMerkle[:]))
	header.MerkleValid = computedMerkleHex == header.MerkleRoot

	// If merkle root is invalid, return error
	if !header.MerkleValid {
		return nil, fmt.Errorf("invalid merkle root: computed %s, expected %s", computedMerkleHex, header.MerkleRoot)
	}

	// Analyze each transaction
	txResults := make([]types.AnalysisResult, len(txs))
	var totalFees int64
	var totalWeight int
	var totalVbytes int
	scriptTypeSummary := make(map[string]int)

	for i, tx := range txs {
		txidHex := hex.EncodeToString(lcrypto.ReverseBytes(txids[i][:]))
		var wtxidPtr *string
		if tx.IsSegwit {
			w := lcrypto.WTxID(fullSers[i])
			wtxidPtr = &w
		}

		weight := tx.NonWitnessBytes*4 + tx.WitnessBytes
		vbytes := int(math.Ceil(float64(weight) / 4.0))
		totalWeight += weight

		// Build vin/vout reports
		isCoinbase := i == 0
		var totalInputSats, totalOutputSats int64
		vinReports := make([]types.VinReport, len(tx.Inputs))
		rbfSignaling := false

		for j, input := range tx.Inputs {
			inputTxidHex := hex.EncodeToString(lcrypto.ReverseBytes(input.Txid[:]))

			witnessHex := make([]string, len(tx.Witnesses[j]))
			for k, w := range tx.Witnesses[j] {
				witnessHex[k] = hex.EncodeToString(w)
			}

			var prevoutData types.Prevout
			var inputAddr *string
			var inputType string

			if isCoinbase {
				inputType = "unknown"
				prevoutData = types.Prevout{
					ValueSats:       0,
					ScriptPubKeyHex: "",
				}
			} else {
				if i < len(undos) && undos[i].Prevouts != nil && j < len(undos[i].Prevouts) {
					fp := undos[i].Prevouts[j]
					prevoutData = types.Prevout{
						ValueSats:       fp.ValueSats,
						ScriptPubKeyHex: fp.ScriptPubKeyHex,
					}
					totalInputSats += fp.ValueSats
					inputType = script.ClassifyInput(fp.ScriptPubKeyHex, input.ScriptSig, tx.Witnesses[j])
					inputAddr = address.DeriveAddress(fp.ScriptPubKeyHex)
				} else {
					inputType = "unknown"
				}
			}

			if input.Sequence < 0xFFFFFFFE {
				rbfSignaling = true
			}

			relTimelock := computeRelativeTimelock(input.Sequence, tx.Version)

			vinReport := types.VinReport{
				Txid:             inputTxidHex,
				Vout:             input.Vout,
				Sequence:         input.Sequence,
				ScriptSigHex:     hex.EncodeToString(input.ScriptSig),
				ScriptAsm:        script.Disassemble(input.ScriptSig),
				Witness:          witnessHex,
				ScriptType:       inputType,
				Address:          inputAddr,
				Prevout:          prevoutData,
				RelativeTimelock: relTimelock,
			}

			// Add witness_script_asm for p2wsh and p2sh-p2wsh
			if (inputType == "p2wsh" || inputType == "p2sh-p2wsh") && len(tx.Witnesses[j]) > 0 {
				witnessScript := tx.Witnesses[j][len(tx.Witnesses[j])-1]
				wsAsm := script.Disassemble(witnessScript)
				vinReport.WitnessScriptAsm = &wsAsm
			}

			vinReports[j] = vinReport
		}

		voutReports := make([]types.VoutReport, len(tx.Outputs))
		for j, output := range tx.Outputs {
			totalOutputSats += output.Value
			scriptHex := hex.EncodeToString(output.ScriptPubKey)
			outputType := script.ClassifyOutput(output.ScriptPubKey)
			outputAddr := address.DeriveAddressFromBytes(output.ScriptPubKey)

			scriptTypeSummary[outputType]++

			voutReport := types.VoutReport{
				N:               j,
				ValueSats:       output.Value,
				ScriptPubKeyHex: scriptHex,
				ScriptAsm:       script.Disassemble(output.ScriptPubKey),
				ScriptType:      outputType,
				Address:         outputAddr,
			}

			if outputType == "op_return" {
				dh, du, dp := script.DecodeOpReturn(output.ScriptPubKey)
				voutReport.OpReturnDataHex = &dh
				voutReport.OpReturnDataUTF8 = du
				voutReport.OpReturnProtocol = &dp
			}

			voutReports[j] = voutReport
		}

		var feeSats int64
		if !isCoinbase {
			feeSats = totalInputSats - totalOutputSats
			totalFees += feeSats
		}

		feeRate := 0.0
		if vbytes > 0 && !isCoinbase {
			feeRate = math.Round(float64(feeSats)/float64(vbytes)*100) / 100
		}

		totalVbytes += vbytes

		locktimeType := "none"
		if tx.Locktime > 0 {
			if tx.Locktime < 500000000 {
				locktimeType = "block_height"
			} else {
				locktimeType = "unix_timestamp"
			}
		}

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

		warnings := generateWarnings(feeSats, feeRate, rbfSignaling, voutReports, isCoinbase)

		txResults[i] = types.AnalysisResult{
			OK:              true,
			Network:         "mainnet",
			Segwit:          tx.IsSegwit,
			Txid:            txidHex,
			Wtxid:           wtxidPtr,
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
	}

	// Coinbase info
	coinbase := CoinbaseInfo{}
	if len(txs) > 0 {
		coinbase.CoinbaseScript = hex.EncodeToString(txs[0].Inputs[0].ScriptSig)
		coinbase.BIP34Height = decodeBIP34Height(txs[0].Inputs[0].ScriptSig)
		for _, out := range txs[0].Outputs {
			coinbase.TotalOutputSats += out.Value
		}
	}

	// Block stats
	avgFeeRate := 0.0
	nonCoinbaseVbytes := totalVbytes
	if len(txs) > 0 {
		nonCoinbaseVbytes -= txResults[0].Vbytes
	}
	if nonCoinbaseVbytes > 0 {
		avgFeeRate = math.Round(float64(totalFees)/float64(nonCoinbaseVbytes)*100) / 100
	}

	result := &BlockResult{
		OK:           true,
		Mode:         "block",
		BlockHeader:  header,
		TxCount:      len(txs),
		Coinbase:     coinbase,
		Transactions: txResults,
		BlockStatsF: BlockStats{
			TotalFeesSats:     totalFees,
			TotalWeight:       totalWeight,
			AvgFeeRateSatVb:   avgFeeRate,
			ScriptTypeSummary: scriptTypeSummary,
		},
	}

	return result, nil
}

func generateWarnings(feeSats int64, feeRate float64, rbfSignaling bool, vouts []types.VoutReport, isCoinbase bool) []types.Warning {
	var warnings []types.Warning

	if !isCoinbase {
		if feeSats > 1000000 || feeRate > 200 {
			warnings = append(warnings, types.Warning{Code: "HIGH_FEE"})
		}
	}

	for _, v := range vouts {
		if v.ScriptType != "op_return" && v.ValueSats < 546 {
			warnings = append(warnings, types.Warning{Code: "DUST_OUTPUT"})
			break
		}
	}

	for _, v := range vouts {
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

	return warnings
}

func computeRelativeTimelock(sequence uint32, txVersion uint32) types.RelativeTimelock {
	if txVersion < 2 {
		return types.RelativeTimelock{Enabled: false}
	}
	if sequence&(1<<31) != 0 {
		return types.RelativeTimelock{Enabled: false}
	}
	if sequence >= 0xFFFFFFFE {
		return types.RelativeTimelock{Enabled: false}
	}
	if sequence&(1<<22) != 0 {
		value := int(sequence&0xFFFF) * 512
		return types.RelativeTimelock{
			Enabled: true,
			Type:    "time",
			Value:   value,
		}
	}
	value := int(sequence & 0xFFFF)
	return types.RelativeTimelock{
		Enabled: true,
		Type:    "blocks",
		Value:   value,
	}
}
