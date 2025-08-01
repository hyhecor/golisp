(setq os (go:import "os"))

(print (.Getenv os "HOME"))
(print (.Getenv os "SHELL"))