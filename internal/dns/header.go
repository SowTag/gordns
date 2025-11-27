package dns

import (
	"errors"
	"fmt"
)

const HeaderByteCount = 12

var HeaderNotLongEnoughError = errors.New("header byte count not long enough")

type Header struct {
	TransactionID         uint16
	QueryResponse         bool
	Opcode                uint8 // 4 bits (0 = QUERY/standard query, 1 = IQUERY/inverse query, 2 = STATUS/server status request)
	AuthoritativeAnswer   bool
	TruncatedResponse     bool
	RecursionDesired      bool
	RecursionAvailable    bool
	AuthenticData         bool
	CheckingDisabled      bool
	ResponseCode          uint8 // 4 bits (0 = NOERROR, 1 = FORMERR/format error, 2 = SERVFAIL, 3 = NXDOMAIN/nonexistent domain)
	NumberOfQuestions     uint16
	NumberOfAnswers       uint16
	NumberOfAuthorityRRs  uint16
	NumberOfAdditionalRRs uint16
}

// network byte order is big endian
func uint16FromTwoBytes(msb, lsb byte) uint16 {
	return uint16(msb)<<8 | uint16(lsb)
}

func CreateHeaderFromBytes(bytes []byte) (*Header, error) {
	if len(bytes) < HeaderByteCount {
		return nil, HeaderNotLongEnoughError
	}

	headerBytes := bytes[:HeaderByteCount]

	return &Header{
		TransactionID:         uint16FromTwoBytes(headerBytes[0], headerBytes[1]),
		QueryResponse:         (headerBytes[2] & 0b10000000) != 0,
		Opcode:                (headerBytes[2] & 0b01111000) >> 3,
		AuthoritativeAnswer:   (headerBytes[2] & 0b00000100) != 0,
		TruncatedResponse:     (headerBytes[2] & 0b00000010) != 0,
		RecursionDesired:      (headerBytes[2] & 0b00000001) != 0,
		RecursionAvailable:    (headerBytes[3] & 0b10000000) != 0,
		AuthenticData:         (headerBytes[3] & 0b00100000) != 0,
		CheckingDisabled:      (headerBytes[3] & 0b00010000) != 0,
		ResponseCode:          headerBytes[3] & 0b00001111,
		NumberOfQuestions:     uint16FromTwoBytes(headerBytes[4], headerBytes[5]),
		NumberOfAnswers:       uint16FromTwoBytes(headerBytes[6], headerBytes[7]),
		NumberOfAuthorityRRs:  uint16FromTwoBytes(headerBytes[8], headerBytes[9]),
		NumberOfAdditionalRRs: uint16FromTwoBytes(headerBytes[10], headerBytes[11]),
	}, nil
}

func (h *Header) PrettyPrint() {
	fmt.Printf("TransactionID: %d\n", h.TransactionID)
	fmt.Printf("QueryResponse: %t\n", h.QueryResponse)
	fmt.Printf("Opcode: %d\n", h.Opcode)
	fmt.Printf("AuthoritativeAnswer: %t\n", h.AuthoritativeAnswer)
	fmt.Printf("TruncatedResponse: %t\n", h.TruncatedResponse)
	fmt.Printf("RecursionDesired: %t\n", h.RecursionDesired)
	fmt.Printf("AuthenticData: %t\n", h.AuthenticData)
	fmt.Printf("CheckingDisabled: %t\n", h.CheckingDisabled)
	fmt.Printf("ResponseCode: %d\n", h.ResponseCode)
	fmt.Printf("NumberOfQuestions: %d\n", h.NumberOfQuestions)
	fmt.Printf("NumberOfAnswers: %d\n", h.NumberOfAnswers)
	fmt.Printf("NumberOfAuthorityRRs: %d\n", h.NumberOfAuthorityRRs)
	fmt.Printf("NumberOfAdditionalRRs: %d\n", h.NumberOfAdditionalRRs)
}

func (h *Header) ToBytes(buf []byte) []byte {
	// Flag byte 1 (QR, Opcode, AA, TC, RD)
	flags1 := byte(0)
	if h.QueryResponse {
		flags1 |= 0b10000000
	}
	flags1 |= (h.Opcode & 0x0F) << 3
	if h.AuthoritativeAnswer {
		flags1 |= 0b00000100
	}
	if h.TruncatedResponse {
		flags1 |= 0b00000010
	}
	if h.RecursionDesired {
		flags1 |= 0b00000001
	}

	// Flag byte 2 (RA, Z, AD, CD, RCODE)
	flags2 := byte(0)
	if h.RecursionAvailable {
		flags2 |= 0b10000000
	}
	// Z (bit 6) is reserved/zero
	if h.AuthenticData {
		flags2 |= 0b00100000
	}
	if h.CheckingDisabled {
		flags2 |= 0b00010000
	}
	flags2 |= h.ResponseCode & 0x0F

	buf = append(buf,
		byte(h.TransactionID>>8),
		byte(h.TransactionID&0xFF),
		flags1,
		flags2,
		byte(h.NumberOfQuestions>>8),
		byte(h.NumberOfQuestions&0xFF),
		byte(h.NumberOfAnswers>>8),
		byte(h.NumberOfAnswers&0xFF),
		byte(h.NumberOfAuthorityRRs>>8),
		byte(h.NumberOfAuthorityRRs&0xFF),
		byte(h.NumberOfAdditionalRRs>>8),
		byte(h.NumberOfAdditionalRRs&0xFF),
	)

	return buf
}
