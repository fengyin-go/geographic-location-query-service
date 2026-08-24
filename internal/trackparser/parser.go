package trackparser

type Parser struct{ buffer []byte }

func New() *Parser { return &Parser{buffer: make([]byte, 256)} }

func (p *Parser) Parse(raw string) []byte {
	n := copy(p.buffer, raw)
	return p.buffer[:n]
}
