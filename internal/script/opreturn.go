package script

import (
	"encoding/hex"
	"strings"
	"unicode/utf8"
)

// DecodeOpReturn extracts OP_RETURN payload data
// Returns data_hex, data_utf8, protocol
func DecodeOpReturn(scriptPubKey []byte) (string, *string, string) {
	if len(scriptPubKey) < 1 || scriptPubKey[0] != 0x6a {
		return "", nil, "unknown"
	}

	// Collect all data pushes after OP_RETURN
	var allData []byte
	offset := 1

	for offset < len(scriptPubKey) {
		op := scriptPubKey[offset]
		offset++

		var pushData []byte

		if op >= 0x01 && op <= 0x4b {
			// Direct push
			size := int(op)
			end := offset + size
			if end > len(scriptPubKey) {
				break
			}
			pushData = scriptPubKey[offset:end]
			offset = end
		} else if op == 0x4c { // OP_PUSHDATA1
			if offset >= len(scriptPubKey) {
				break
			}
			size := int(scriptPubKey[offset])
			offset++
			end := offset + size
			if end > len(scriptPubKey) {
				break
			}
			pushData = scriptPubKey[offset:end]
			offset = end
		} else if op == 0x4d { // OP_PUSHDATA2
			if offset+2 > len(scriptPubKey) {
				break
			}
			size := int(scriptPubKey[offset]) | (int(scriptPubKey[offset+1]) << 8)
			offset += 2
			end := offset + size
			if end > len(scriptPubKey) {
				break
			}
			pushData = scriptPubKey[offset:end]
			offset = end
		} else if op == 0x4e { // OP_PUSHDATA4
			if offset+4 > len(scriptPubKey) {
				break
			}
			size := int(scriptPubKey[offset]) | (int(scriptPubKey[offset+1]) << 8) | (int(scriptPubKey[offset+2]) << 16) | (int(scriptPubKey[offset+3]) << 24)
			offset += 4
			end := offset + size
			if end > len(scriptPubKey) {
				break
			}
			pushData = scriptPubKey[offset:end]
			offset = end
		} else {
			// OP_0 or other opcodes — skip (OP_0 pushes empty data)
			if op == 0x00 {
				// OP_0 pushes empty bytes — nothing to add
			}
			// Other opcodes: just skip
			continue
		}

		allData = append(allData, pushData...)
	}

	dataHex := hex.EncodeToString(allData)

	// UTF-8 decode
	var dataUTF8 *string
	if utf8.Valid(allData) {
		s := string(allData)
		dataUTF8 = &s
	}

	// Protocol detection
	protocol := "unknown"
	if strings.HasPrefix(dataHex, "6f6d6e69") {
		protocol = "omni"
	} else if strings.HasPrefix(dataHex, "0109f91102") {
		protocol = "opentimestamps"
	}

	return dataHex, dataUTF8, protocol
}
