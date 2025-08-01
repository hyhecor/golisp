

(print (go:bool 1))
(print (go:bool 0))
(print (go:bool t))
(print (go:bool nil))
(print (type-of (go:bool t)))
(print (go:type-of (go:bool t)))

(print (go:int 1))
(print (go:int 10))
(print (type-of (go:int 1)))
(print (go:type-of (go:int 1)))

(print (go:string "foo"))
(print (go:string (go:bytes "foo")))
(print (type-of (go:string "foo")))
(print (go:type-of (go:string "foo")))

(print (go:bytes "foo"))
(print (type-of (go:bytes "foo")))
(print (go:type-of (go:bytes "foo")))

(print (go:make-slice go:any))
(print (go:append (go:make-slice go:any) t nil 1 2 3 0.1 0.2 0.3 "foo"))


(print (go:type-of "bar"))