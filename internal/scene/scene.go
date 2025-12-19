package scene

type Scene interface {
	Init()    // Inisialisasi scene
	Update()  // Update logic per frame
	Draw()    // Render scene
	Cleanup() // Cleanup resources
}
