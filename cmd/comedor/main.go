package main

import("log";"edu.unap.comedor/internal/bootstrap")
func main(){a,e:=bootstrap.Build();if e!=nil{log.Fatal(e)};a.Run()}