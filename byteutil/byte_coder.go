package byteutil

import (
	"fmt"
	"sort"
)

var (
	// ErrInvalideLetter means invalid letter
	ErrInvalideLetter = fmt.Errorf("ByteCoder: invalid letter")
	// ErrInvalideCode means invalid code
	ErrInvalideCode = fmt.Errorf("ByteCoder: invalid code")
)

// ByteCoder is used to convert betweeen byte and int
type ByteCoder struct {
	Alphabet  []byte
	bytes2int []int // One-based codes reserve zero for a missing byte.
	int2bytes []byte
}

// NewByteCoder Create a ByteCoder type
func NewByteCoder(alphabet []byte) (*ByteCoder, error) {
	if len(alphabet) == 0 {
		return nil, fmt.Errorf("ByteCoder: alphabet should not be empty")
	}

	m := make(map[byte]struct{}, len(alphabet))
	for _, a := range alphabet {
		m[a] = struct{}{}
	}

	alphabet2 := make([]byte, 0, len(m))
	for a := range m {
		alphabet2 = append(alphabet2, a)
	}
	sort.Sort(ByteSlice(alphabet2))

	bytes2int := make([]int, int(alphabet2[len(alphabet2)-1])+1)
	for i, a := range alphabet2 {
		bytes2int[a] = i + 1
	}

	return &ByteCoder{
		Alphabet: alphabet2, bytes2int: bytes2int, int2bytes: append([]byte(nil), alphabet2...),
	}, nil
}

func (coder *ByteCoder) String() string {
	return fmt.Sprintf(`ByteCoder: alphabet:"%s" num:%d`, coder.Alphabet, len(coder.Alphabet))
}

// Encode converts []byte to []int
func (coder *ByteCoder) Encode(s []byte) ([]int, error) {
	code := make([]int, len(s))
	for i, b := range s {
		if int(b) >= len(coder.bytes2int) || coder.bytes2int[b] == 0 {
			return nil, ErrInvalideLetter
		}
		code[i] = coder.bytes2int[b] - 1
	}
	return code, nil
}

// Decode convert []int to []byte
func (coder *ByteCoder) Decode(code []int) ([]byte, error) {
	bytes := make([]byte, len(code))
	for i, b := range code {
		if b < 0 || b >= len(coder.int2bytes) {
			return nil, ErrInvalideCode
		}
		bytes[i] = coder.int2bytes[b]
	}
	return bytes, nil
}
