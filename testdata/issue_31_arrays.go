package testdata

type WithArrays struct {
	Values   [2]StructNested
	Pointers [2]*int
	Numbers  [2]int
}

type ArraysByKey map[string][2]StructNested
