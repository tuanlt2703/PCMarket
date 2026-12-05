package specdetail

import "fmt"

// CompRegistry maps a component type name (i.e: "cpu") to its Component.
type CompRegistry struct {
	componentsDict map[string]ComponentHandler
}

func NewRegistry(components ...ComponentHandler) *CompRegistry {
	registry := &CompRegistry{
		componentsDict: make(map[string]ComponentHandler, len(components)),
	}

	for _, c := range components {
		name := c.GetComponentName()
		registry.componentsDict[name] = c
	}

	return registry
}

func (registry *CompRegistry) GetRegistry(comp_name string) (ComponentHandler, error) {
	comp, exist := registry.componentsDict[comp_name]
	if !exist {
		return nil, fmt.Errorf("specifications for component type %q are not supported", comp_name)
	}

	return comp, nil
}
