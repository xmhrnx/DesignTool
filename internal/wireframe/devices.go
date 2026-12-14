package wireframe

// Device is a frame size preset.
type Device struct {
	Group  string
	Name   string
	Width  float64
	Height float64
}

// Devices lists logical design sizes, grouped for the Kit panel. Names
// are also stable identifiers for the create_frame MCP tool. Android and
// desktop sizes represent one display scaling setting per model.
var Devices = []Device{
	{"Phone", "Phone small", 360, 640},
	{"Phone", "Phone", 390, 844},
	{"Phone", "Phone large", 430, 932},
	{"Phone", "Android", 412, 915},
	{"Phone", "iPhone 16e", 390, 844},
	{"Phone", "iPhone 17", 402, 874},
	{"Phone", "iPhone Air", 420, 912},
	{"Phone", "iPhone 17 Pro Max", 440, 956},
	{"Phone", "Pixel 9", 412, 923},
	{"Phone", "Galaxy S24", 360, 780},
	{"Tablet", "Tablet portrait", 768, 1024},
	{"Tablet", "Tablet landscape", 1024, 768},
	{"Tablet", "Tablet pro", 1024, 1366},
	{"Tablet", "iPad mini (A17 Pro)", 744, 1133},
	{"Tablet", "iPad Pro 11-inch (M4)", 834, 1210},
	{"Tablet", "iPad Pro 13-inch (M4)", 1032, 1376},
	{"Tablet", "Pixel Tablet", 1280, 800},
	{"Desktop", "Laptop", 1280, 800},
	{"Desktop", "Desktop", 1440, 1024},
	{"Desktop", "Wide desktop", 1920, 1080},
	{"Desktop", "MacBook Air 13-inch", 1470, 956},
	{"Desktop", "MacBook Pro 14-inch", 1512, 982},
	{"Desktop", "MacBook Pro 16-inch", 1728, 1117},
	{"Desktop", "Surface Laptop 13.8-inch (150%)", 1536, 1024},
	{"Desktop", "Framework Laptop 13 (150%)", 1504, 1003},
	{"Watch", "Watch 41mm", 176, 215},
	{"Watch", "Watch 45mm", 198, 242},
	{"Watch", "Apple Watch 42mm (Series 10)", 187, 223},
	{"Watch", "Apple Watch 46mm (Series 10)", 208, 248},
	{"Watch", "Apple Watch Ultra 2", 205, 251},
	{"Watch", "Pixel Watch 3 (41mm)", 192, 192},
	{"Watch", "Pixel Watch 3 (45mm)", 228, 228},
	{"Social", "Square post", 1080, 1080},
	{"Social", "Story", 1080, 1920},
	{"Social", "Banner", 1500, 500},
	{"Paper", "A4", 595, 842},
	{"Paper", "Letter", 612, 792},
	{"Presentation", "Slide 16:9", 1920, 1080},
}
