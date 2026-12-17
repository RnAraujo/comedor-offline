package bootstrap
import("edu.unap.comedor/internal/app";"edu.unap.comedor/internal/config";"edu.unap.comedor/internal/context")
func Build()(*app.Application,error){c,e:=config.Load();if e!=nil{return nil,e};return app.New(&context.ApplicationContext{Config:c}),nil}