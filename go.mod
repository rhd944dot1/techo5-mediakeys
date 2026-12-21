module github.com/rhd944dot1/techo5-mediakeys

go 1.27.0

require github.com/HuskerMinion/techo5/echod v0.0.0

// buttons.claim (claim1) is not in a TECHO5 release yet: build against the branch that adds it
// (rhd944dot1/techo5, buttons-claim), until it is merged.
replace github.com/HuskerMinion/techo5/echod => github.com/rhd944dot1/techo5/echod v0.0.0-20261221203826-29005ce0559e
