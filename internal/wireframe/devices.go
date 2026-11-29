package wireframe

// Device is a frame size preset.
type Device struct {
	Group  string
	Name   string
	Width  float64
	Height float64
}

// Devices lists the frame presets the frame tool offers.
var Devices = []Device{
	{"Phone", "Phone small", 360, 640},
	{"Phone", "Phone", 390, 844},
	{"Phone", "Phone large", 430, 932},
	{"Phone", "Android", 412, 915},
	{"Tablet", "Tablet portrait", 768, 1024},
	{"Tablet", "Tablet landscape", 1024, 768},
	{"Tablet", "Tablet pro", 1024, 1366},
	{"Desktop", "Laptop", 1280, 800},
	{"Desktop", "Desktop", 1440, 1024},
	{"Desktop", "Wide desktop", 1920, 1080},
	{"Watch", "Watch 41mm", 176, 215},
	{"Watch", "Watch 45mm", 198, 242},
	{"Social", "Square post", 1080, 1080},
	{"Social", "Story", 1080, 1920},
	{"Social", "Banner", 1500, 500},
	{"Paper", "A4", 595, 842},
	{"Paper", "Letter", 612, 792},
	{"Presentation", "Slide 16:9", 1920, 1080},
}
