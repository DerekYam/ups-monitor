package protocol

func BuildCommandQ1() []byte {
	return []byte("Q1\r")
}

func BuildCommandF() []byte {
	return []byte("F\r")
}

func BuildCommandQF() []byte {
	return []byte("QF\r")
}

func BuildCommandQV() []byte {
	return []byte("QV\r")
}
