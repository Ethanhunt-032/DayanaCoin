package blockchain

type Chain struct {
	Blocks []*Block
}

func NewChain() *Chain {
	genesis := NewGenesisBlock()
	return &Chain{
		Blocks: []*Block{genesis},
	}
}

func (c *Chain) Tip() *Block {
	return c.Blocks[len(c.Blocks)-1]
}

func (c *Chain) AppendBlock(b *Block) {
	c.Blocks = append(c.Blocks, b)
}
