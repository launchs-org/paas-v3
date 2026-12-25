package model

// SpecLink は、作ったワークロードと spec の結び付け。
type SpecLink struct {
	// WorkloadID、ProjectID、UserID は、作ったワークロードと持ち主。
	WorkloadID string
	ProjectID  string
	UserID     string
	// SpecID と SpecVersion は、元にした spec と版。SpecID が空なら、Name の spec を新しく作る。
	SpecID      string
	SpecVersion int
	Name        string
	// RuntimeVersion は、runtime の版。
	RuntimeVersion int
	// Image と Ciphertext は、新しく作る spec の中身(暗号化)。
	Image      string
	Ciphertext []byte
}
