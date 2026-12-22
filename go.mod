module github.com/rhd944dot1/techo5-mediakeys

go 1.27.0

require github.com/HuskerMinion/techo5/echod v0.0.0

require (
	github.com/klauspost/compress v1.17.11 // indirect
	golang.org/x/sys v0.48.0 // indirect
)

// buttons.claim (claim1) is not in a TECHO5 release yet: build against the branch that adds it
// (rhd944dot1/techo5, buttons-claim), until it is merged.
replace github.com/HuskerMinion/techo5/echod => github.com/rhd944dot1/techo5/echod v0.0.0-20261222072245-b9cc90340609

tool github.com/HuskerMinion/techo5/echod/cmd/mkcatalog
