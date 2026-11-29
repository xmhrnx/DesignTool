package css

// Rule is one selector with its declarations. Order is the rule's
// position in the sheet, which breaks specificity ties.
type Rule struct {
	Selector Selector
	Decls    []Decl
	Order    int
}
