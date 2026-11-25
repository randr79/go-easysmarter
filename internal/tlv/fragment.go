package tlv

import "fmt"

// MaxPayloadSize is the maximum sum of TLV value bytes sent without fragmentation.
const MaxPayloadSize = 1400

// Fragment splits an oversized single TLV into protocol-offset slots.
// For a 2000-byte value, slot 1 contains data[0:1000] and slot 0 contains
// data[1000:2000]. Callers must transmit slots in descending order so slot 0 is
// sent last.
func Fragment(items []TLV) ([][]TLV, error) {
	payloadSize := 0
	for _, item := range items {
		if item.Length() > maxLen {
			return nil, InvalidPayloadError{
				format: "maximum tlv size is %d, got %d",
				params: []any{maxLen, item.Length()},
			}
		}
		payloadSize += item.Length()
	}

	if payloadSize <= MaxPayloadSize {
		return [][]TLV{items}, nil
	}

	if len(items) != 1 {
		return nil, fmt.Errorf(
			"cannot fragment payload of %d bytes containing %d TLVs; only a single TLV can be fragmented",
			payloadSize,
			len(items),
		)
	}

	fragments := fragment(items[0], 0)
	result := make([][]TLV, len(fragments))
	for i, v := range fragments {
		result[i] = []TLV{v}
	}
	return result, nil
}

// Fragment splits item.Value into chunks. Fragment slots are zero-based protocol
//
// offsets: the first chunk is at the highest offset and the last chunk is at
// zero. Sending the returned slice in reverse order therefore emits fragment 0
// last.
func fragment(item TLV, customChunksize uint16) []TLV {

	chunkSize := DefaultChunkSize
	if customChunksize != 0 {
		chunkSize = int(customChunksize)
	}
	chunkCount := len(item.Value) / chunkSize
	if len(item.Value)%chunkSize != 0 {
		chunkCount += 1
	}
	fragments := make([]TLV, chunkCount)
	for i := 0; i < chunkCount; i++ {
		end := chunkSize * (i + 1)
		if end > len(item.Value) {
			end = len(item.Value)
		}
		fragments[uint16(chunkCount-i-1)] = TLV{
			Type:  item.Type,
			Value: append([]byte(nil), item.Value[chunkSize*i:end]...),
		}
	}
	return fragments

}
