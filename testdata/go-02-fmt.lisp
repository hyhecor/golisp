(setq fmt (go:import "fmt"))

(.Printf fmt "hello, world~!\n", (go:append (go:make-slice go:any)))

(.Printf fmt "bool: %v int: %v slice: %v slice: %v\n" (go:append (go:make-slice go:any) 
    (go:bool 1)
    (go:int 1)
    (go:make-slice go:any)
    (go:append (go:make-slice go:any) t nil 1 2 3 0.1 0.2 0.3 "foo")))