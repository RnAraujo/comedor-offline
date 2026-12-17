package app
import("fmt";"edu.unap.comedor/internal/context")
type Application struct{Ctx *context.ApplicationContext}
func New(c *context.ApplicationContext)*Application{return &Application{Ctx:c}}
func (a *Application) Run(){fmt.Println("COMEDOR OFFLINE");fmt.Println(a.Ctx.Config.Application.Version)}