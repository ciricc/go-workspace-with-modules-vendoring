package module2

type Initialize interface {
	Initialize() error
}

type Module2 struct{}

func NewModule2() *Module2 {
	return &Module2{}
}

func (m *Module2) Initialize() error {
	return nil
}

var _ Initialize = (*Module2)(nil)
