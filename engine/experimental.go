package engine

// ExperimentalBindStruct tells Engine to use the new bind struct feature.
func ExperimentalBindStruct() Option {
	return optionFunc(func(v *Engine) {
		v.experimentalBindStruct = true
	})
}
