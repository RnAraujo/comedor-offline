package config
import("encoding/json";"os")
func Load()(*Config,error){b,e:=os.ReadFile("config.json");if e!=nil{return nil,e};var c Config;if e=json.Unmarshal(b,&c);e!=nil{return nil,e};return &c,nil}