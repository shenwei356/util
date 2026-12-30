package byteutil

import (
	"testing"
)

func TestByteCoder(t *testing.T) {
	coder, err := NewByteCoder([]byte("acgtryswkmbdhvACGTRYSWKMBDHV"))
	if err != nil {
		t.Error(err)
	}

	dna2int, err := coder.Encode([]byte("Jj"))
	if err != ErrInvalideLetter {
		t.Error(err)
	}

	dna2int, err = coder.Encode([]byte("acTg"))
	if err != nil {
		t.Error(err)
	}
	int2dna, err := coder.Decode(dna2int)
	if err != nil {
		t.Error(err)
	}

	if string(int2dna) != "acTg" {
		t.Errorf("ByteCoder test error")
	}

}

func TestByteCoderBoundaries(t *testing.T) {
	coder, err := NewByteCoder([]byte{0, 'A'})
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range []byte{1, 'B', 255} {
		if _, err := coder.Encode([]byte{b}); err != ErrInvalideLetter {
			t.Errorf("Encode(%d) returned %v", b, err)
		}
	}
	for _, code := range []int{-1, 2} {
		if _, err := coder.Decode([]int{code}); err != ErrInvalideCode {
			t.Errorf("Decode(%d) returned %v", code, err)
		}
	}
	codes, err := coder.Encode([]byte{0, 'A'})
	if err != nil || len(codes) != 2 || codes[0] != 0 || codes[1] != 1 {
		t.Fatalf("Encode returned %v, %v", codes, err)
	}
	decoded, err := coder.Decode(codes)
	if err != nil || string(decoded) != "\x00A" {
		t.Fatalf("Decode returned %q, %v", decoded, err)
	}
}
