package specdetail

import "github.com/gin-gonic/gin"

// ComponentHandler is implemented once per component type (cpu, gpu, ...) and registered in specdetail/module.
// This is just an abstract base class:
//   the specdetail module only interact with this interface but never to the specific cpu/gpu code directly.
type ComponentHandler interface {
	GetComponentName() string
	GetByID(c *gin.Context, id int) (any, error)
	Create(c *gin.Context, id int) (any, error)
	Update(c *gin.Context, id int) (any, error)
	Delete(c *gin.Context, id int) error
}
