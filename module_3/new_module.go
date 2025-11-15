package module3

type Module3 struct{}

func NewModule3() *Module3 {
	return &Module3{}
}

func (m *Module3) Initialize() error {
	return nil
}

var _ Initialize = (*Module3)(nil)