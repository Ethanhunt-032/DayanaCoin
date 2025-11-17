package blockchain

import (
	"encoding/hex"
	"math/big"
	"time"
)

func computeTarget(bits uint32) *big.Int {
	target := big.NewInt(1)
	target.Lsh(target, 240) // Very easy target for early testing
	return target
}

func MineBlock(prev *Block, txs []string, bits uint32, height int64) *Block {
	header := BlockHeader{
		Version:       1,
		PrevBlockHash: HashBlock(prev.Header),
		MerkleRoot:    "MERKLE-TODO",
		Timestamp:     time.Now().Unix(),
		Bits:          bits,
		Nonce:         0,
		Height:        height,
	}

	target := computeTarget(bits)
	var nonce uint32 = 0

	for {
		header.Nonce = nonce

		// Compute test hash
		test := HashBlock(header)
		hashBytes, _ := hex.DecodeString(test)
		hashInt := new(big.Int).SetBytes(hashBytes)

		if hashInt.Cmp(target) == -1 {
			// Found a valid block
			return &Block{
				Header:       header,
				Transactions: txs,
			}
		}

		nonce++
	}
}
