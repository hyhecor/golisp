(setq time (go:import "time"))

(print (. time RFC3339))
(print (. time DateTime))
(print (. time TimeOnly))

(print (.Now time))

(let ((now (.Now time)))
    (print now)
    (print (.Format now (. time RFC3339)))
    (print (.Format now (. time DateTime)))
    (print (.Format now (. time TimeOnly))))
