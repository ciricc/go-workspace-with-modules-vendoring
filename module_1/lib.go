package module1

import (
	"fmt"
	"log"

	module2 "github.com/ciricc/go-workspace-with-modules-vendoring/module_2"
)

type OtherModule interface {
	Initialize() error
}

type Module1 struct {
	module2 OtherModule
}

func NewModule1() *Module1 {
	return &Module1{
		module2: module2.NewModule2(),
	}
}

func (m *Module1) Initialize() error {
	if err := m.module2.Initialize(); err != nil {
		return fmt.Errorf("module2.Initialize: %w", err)
	}

	log.Println("Module1 initialized")

	return nil
}
