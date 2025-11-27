package dns

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
)

func getTestHeader() (*Header, []byte) {
	expectedBytes := []byte{
		0x12, 0x34, // TransactionID
		0x8D,       // Flags: QR=1, Opcode=1, AA=1, TC=0, RD=1
		0x92,       // Flags: RA=1, Z=0, AD=0, CD=1, RCODE=2
		0x00, 0x01, // NumberOfQuestions
		0x00, 0x02, // NumberOfAnswers
		0x00, 0x03, // NumberOfAuthorityRRs
		0x00, 0x04, // NumberOfAdditionalRRs
	}

	return &Header{
		TransactionID:         0x1234,
		QueryResponse:         true,
		Opcode:                1, // IQUERY
		AuthoritativeAnswer:   true,
		TruncatedResponse:     false,
		RecursionDesired:      true,
		RecursionAvailable:    true,
		AuthenticData:         false,
		CheckingDisabled:      true,
		ResponseCode:          2, // SERVFAIL
		NumberOfQuestions:     1,
		NumberOfAnswers:       2,
		NumberOfAuthorityRRs:  3,
		NumberOfAdditionalRRs: 4,
	}, expectedBytes
}

func TestHeader_ToBytes(t *testing.T) {
	h, expectedBytes := getTestHeader()

	var buf []byte
	actualBytes := h.ToBytes(buf)

	if !bytes.Equal(expectedBytes, actualBytes) {
		t.Errorf("ToBytes() got = %X, want %X", actualBytes, expectedBytes)
	}
}

func TestCreateHeaderFromBytes(t *testing.T) {
	t.Run("valid byte slice", func(t *testing.T) {
		expectedHeader, headerBytes := getTestHeader()

		actualHeader, err := CreateHeaderFromBytes(headerBytes)
		if err != nil {
			t.Fatalf("CreateHeaderFromBytes() returned an unexpected error: %v", err)
		}

		if !reflect.DeepEqual(expectedHeader, actualHeader) {
			t.Errorf("CreateHeaderFromBytes() got = %+v, want %+v", actualHeader, expectedHeader)
		}
	})

	t.Run("byte slice too short", func(t *testing.T) {
		shortBytes := []byte{0x12, 0x34}
		_, err := CreateHeaderFromBytes(shortBytes)
		if !errors.Is(err, HeaderNotLongEnoughError) {
			t.Errorf("CreateHeaderFromBytes() with short slice; got err = %v, want err = %v", err, HeaderNotLongEnoughError)
		}
	})
}

func TestHeader_RoundTrip(t *testing.T) {
	originalHeader, _ := getTestHeader()

	var buf []byte
	headerBytes := originalHeader.ToBytes(buf)

	if len(headerBytes) != HeaderByteCount {
		t.Fatalf("ToBytes() produced a byte slice of incorrect length. got = %d, want = %d", len(headerBytes), HeaderByteCount)
	}

	parsedHeader, err := CreateHeaderFromBytes(headerBytes)
	if err != nil {
		t.Fatalf("CreateHeaderFromBytes() returned an unexpected error during round trip: %v", err)
	}

	if !reflect.DeepEqual(originalHeader, parsedHeader) {
		t.Errorf("Header after round trip does not match original.\nOriginal: %+v\nParsed:   %+v", originalHeader, parsedHeader)
	}
}
