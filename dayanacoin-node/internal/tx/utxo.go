package tx

type UTXO struct {
	TxID   string
	Index  int
	Amount int64
	Owner  string
}
