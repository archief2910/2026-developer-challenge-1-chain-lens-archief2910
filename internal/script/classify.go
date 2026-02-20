package script

import (
	"encoding/hex"
)

// ClassifyOutput classifies an output scriptPubKey
func ClassifyOutput(scriptPubKey []byte) string {
	n := len(scriptPubKey)

	// P2PKH: OP_DUP OP_HASH160 OP_PUSHBYTES_20 <20 bytes> OP_EQUALVERIFY OP_CHECKSIG
	// 76 a9 14 <20> 88 ac
	if n == 25 && scriptPubKey[0] == 0x76 && scriptPubKey[1] == 0xa9 &&
		scriptPubKey[2] == 0x14 && scriptPubKey[23] == 0x88 && scriptPubKey[24] == 0xac {
		return "p2pkh"
	}

	// P2SH: OP_HASH160 OP_PUSHBYTES_20 <20 bytes> OP_EQUAL
	// a9 14 <20> 87
	if n == 23 && scriptPubKey[0] == 0xa9 && scriptPubKey[1] == 0x14 && scriptPubKey[22] == 0x87 {
		return "p2sh"
	}

	// P2WPKH: OP_0 OP_PUSHBYTES_20 <20 bytes>
	// 00 14 <20>
	if n == 22 && scriptPubKey[0] == 0x00 && scriptPubKey[1] == 0x14 {
		return "p2wpkh"
	}

	// P2WSH: OP_0 OP_PUSHBYTES_32 <32 bytes>
	// 00 20 <32>
	if n == 34 && scriptPubKey[0] == 0x00 && scriptPubKey[1] == 0x20 {
		return "p2wsh"
	}

	// P2TR: OP_1 OP_PUSHBYTES_32 <32 bytes>
	// 51 20 <32>
	if n == 34 && scriptPubKey[0] == 0x51 && scriptPubKey[1] == 0x20 {
		return "p2tr"
	}

	// OP_RETURN: starts with 0x6a
	if n >= 1 && scriptPubKey[0] == 0x6a {
		return "op_return"
	}

	return "unknown"
}

// ClassifyInput classifies an input's spending type based on the prevout script, scriptSig, and witness
func ClassifyInput(prevoutScriptHex string, scriptSig []byte, witness [][]byte) string {
	prevoutScript, err := hex.DecodeString(prevoutScriptHex)
	if err != nil {
		return "unknown"
	}

	prevoutType := ClassifyOutput(prevoutScript)

	switch prevoutType {
	case "p2pkh":
		return "p2pkh"
	case "p2wpkh":
		return "p2wpkh"
	case "p2wsh":
		return "p2wsh"
	case "p2tr":
		return classifyTaprootInput(witness)
	case "p2sh":
		return classifyP2SHInput(scriptSig, witness)
	default:
		return "unknown"
	}
}

func classifyTaprootInput(witness [][]byte) string {
	if len(witness) == 0 {
		return "unknown"
	}

	// Check if last item is an annex (starts with 0x50)
	witnessItems := witness
	if len(witnessItems) >= 2 && len(witnessItems[len(witnessItems)-1]) > 0 && witnessItems[len(witnessItems)-1][0] == 0x50 {
		witnessItems = witnessItems[:len(witnessItems)-1]
	}

	// Keypath: single witness item (64 or 65 bytes signature)
	if len(witnessItems) == 1 && (len(witnessItems[0]) == 64 || len(witnessItems[0]) == 65) {
		return "p2tr_keypath"
	}

	// Scriptpath: 2+ items, last item is control block (starts with 0xc0 or 0xc1)
	if len(witnessItems) >= 2 {
		controlBlock := witnessItems[len(witnessItems)-1]
		if len(controlBlock) >= 33 && (controlBlock[0]&0xfe) == 0xc0 {
			return "p2tr_scriptpath"
		}
	}

	return "p2tr_keypath" // Default for taproot
}

func classifyP2SHInput(scriptSig []byte, witness [][]byte) string {
	if len(witness) > 0 && len(witness[0]) > 0 || (len(witness) > 1) {
		// Has witness data -> nested segwit
		// Extract redeem script from scriptSig (last push)
		redeemScript := extractLastPush(scriptSig)
		if redeemScript != nil {
			redeemType := ClassifyOutput(redeemScript)
			switch redeemType {
			case "p2wpkh":
				return "p2sh-p2wpkh"
			case "p2wsh":
				return "p2sh-p2wsh"
			}
		}
		// Fallback: determine by witness item count
		if len(witness) == 2 {
			return "p2sh-p2wpkh"
		}
		return "p2sh-p2wsh"
	}
	return "unknown" // Regular P2SH (we just call it unknown per spec)
}

// extractLastPush extracts the last data push from a script
func extractLastPush(script []byte) []byte {
	if len(script) == 0 {
		return nil
	}

	var lastPush []byte
	offset := 0
	for offset < len(script) {
		op := script[offset]
		offset++
		if op >= 0x01 && op <= 0x4b {
			// Direct push
			end := offset + int(op)
			if end > len(script) {
				return lastPush
			}
			lastPush = script[offset:end]
			offset = end
		} else if op == 0x4c { // OP_PUSHDATA1
			if offset >= len(script) {
				return lastPush
			}
			size := int(script[offset])
			offset++
			end := offset + size
			if end > len(script) {
				return lastPush
			}
			lastPush = script[offset:end]
			offset = end
		} else if op == 0x4d { // OP_PUSHDATA2
			if offset+2 > len(script) {
				return lastPush
			}
			size := int(script[offset]) | (int(script[offset+1]) << 8)
			offset += 2
			end := offset + size
			if end > len(script) {
				return lastPush
			}
			lastPush = script[offset:end]
			offset = end
		} else if op == 0x4e { // OP_PUSHDATA4
			if offset+4 > len(script) {
				return lastPush
			}
			size := int(script[offset]) | (int(script[offset+1]) << 8) | (int(script[offset+2]) << 16) | (int(script[offset+3]) << 24)
			offset += 4
			end := offset + size
			if end > len(script) {
				return lastPush
			}
			lastPush = script[offset:end]
			offset = end
		}
		// Other opcodes: just skip (no push data)
	}
	return lastPush
}

// HasNonEmptyWitness checks if witness has any non-empty items
func HasNonEmptyWitness(witness [][]byte) bool {
	for _, item := range witness {
		if len(item) > 0 {
			return true
		}
	}
	return false
}
