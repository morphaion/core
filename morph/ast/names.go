package ast

func (k OriginKind) String() string {
	return [...]string{"?", "renamed", "merged", "split"}[min(int(k), 3)]
}

func (k PlaceKind) String() string {
	return [...]string{"?", "module", "type", "type header", "event header", "rule", "rule header", "field", "field type", "inside"}[min(int(k), 9)]
}

func (k KindItemKind) String() string {
	return [...]string{"?", "header", "once", "optional", "many", "body inline", "bare", "native", "means"}[min(int(k), 8)]
}

// String returns the name with its parts joined by dots.
func (n QName) String() string {
	s := ""
	for i, p := range n.Parts {
		if i > 0 {
			s += "."
		}
		s += p.Name
	}
	return s
}
