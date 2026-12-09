package specdetail

import "context"

// ComponentHandler is implemented once per component type (cpu, gpu, ...) and registered in specdetail/module.
// This is just an abstract base class:
//   the specdetail module only interact with this interface but never to the specific cpu/gpu code directly.
type ComponentHandler interface {
	GetComponentName() string
	GetByID(ctx context.Context, id int) (any, error)
	Create(ctx context.Context, id int) (any, error)
	Update(ctx context.Context, id int) (any, error)
	Delete(ctx context.Context, id int) error
}
