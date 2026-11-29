package font

// weight pairs a style name suffix with its CSS weight.
type weight struct {
	suffix string
	value  int
}

// weights lists weight suffixes, longer names first so that
// "SemiBold" is matched before "Bold".
var weights = []weight{
	{"extralight", 200}, {"ultralight", 200}, {"semibold", 600}, {"demibold", 600},
	{"extrabold", 800}, {"ultrabold", 800}, {"hairline", 100}, {"regular", 400},
	{"medium", 500}, {"normal", 400}, {"heavy", 800}, {"black", 900}, {"light", 300},
	{"thin", 100}, {"bold", 700}, {"book", 400}, {"roman", 400},
}
