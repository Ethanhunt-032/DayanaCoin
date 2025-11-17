package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

type BlockHeader struct {
	Version        int32
	PrevBlockHash  string
	MerkleRoot     string
	Timestamp      int64
	Bits           uint32
	Nonce          uint32
	Height         int64
}

type Block struct {
	Header       BlockHeader
	Transactions []string
}

// HashBlock → hash of block header
func HashBlock(header BlockHeader) string {
	raw := fmt.Sprintf(
		"%s%s%d%d%d",
		header.PrevBlockHash,
		header.MerkleRoot,
		header.Timestamp,
		header.Nonce,
		header.Height,
	)

	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}

// NewGenesisBlock → first block of DayanaCoin
func NewGenesisBlock() *Block {
	header := BlockHeader{
		Version:       1,
		PrevBlockHash: "",
		MerkleRoot:    "DAYANACOIN-GENESIS",
		Timestamp:     time.Now().Unix(),
		Bits:          0x1d00ffff,
		Nonce:         0,
		Height:        0,
	}

	return &Block{
		Header:       header,
		Transactions: []string{"DayanaCoin Genesis Block"},
	}
}
