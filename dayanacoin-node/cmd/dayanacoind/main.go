package main

import (
	"fmt"
	"dayanacoin-node/internal/blockchain"
)

func main() {
	fmt.Println("🔥 DayanaCoin Node Starting...")
	chain := blockchain.NewChain()

	fmt.Println("Genesis block hash:", blockchain.HashBlock(chain.Blocks[0].Header))

	// Mine 3 blocks for testing
	for i := 1; i <= 3; i++ {
		prev := chain.Tip()
		newBlock := blockchain.MineBlock(
			prev,
			[]string{"coinbase: miner_reward"},
			prev.Header.Bits,
			prev.Header.Height+1,
		)
		chain.AppendBlock(newBlock)
		fmt.Println("⛏️  Block mined → height:", newBlock.Header.Height)
	}

	fmt.Println("Total blocks:", len(chain.Blocks))
}
