package dependent

// Append : Π n m. Vec n -> Vec m -> Vec (n + m).
func Append() Pi {
	return Pi{
		Binders: 2, Inputs: []Index{Var(0), Var(1)},
		Result: Family{Length: Add(Var(0), Var(1))},
		Body:   Block{Steps: []Step{PushFold{0, 1, Add(Var(0), Var(1))}}, Return: 2},
	}
}

// Filter : Π n. Vec n -> Σ k. Vec k. Keep the positive elements.
func Filter() Pi {
	return Pi{
		Binders: 1, Inputs: []Index{Var(0)},
		Result: Family{Sigma: true, Length: Var(1)},
		Body:   Block{Steps: []Step{Positive{0}, Pack{1, 1, Var(1)}}, Return: 2},
	}
}
