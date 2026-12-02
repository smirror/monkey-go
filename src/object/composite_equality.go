package object

func (c *valueComparison) arrays(left, right *Array) (bool, error) {
	if len(left.Elements) != len(right.Elements) {
		return false, nil
	}
	for i, item := range left.Elements {
		if equal, err := c.equal(item, right.Elements[i]); !equal || err != nil {
			return equal, err
		}
	}
	return true, nil
}

func (c *valueComparison) hashes(left, right *HashMap) (bool, error) {
	if len(left.Pairs) != len(right.Pairs) {
		return false, nil
	}
	for key, pair := range left.Pairs {
		other, ok := right.Pairs[key]
		if !ok {
			return false, nil
		}
		if equal, err := c.hashPair(pair, other); !equal || err != nil {
			return equal, err
		}
	}
	return true, nil
}

func (c *valueComparison) hashPair(left, right HashPair) (bool, error) {
	if equal, err := c.equal(left.Key, right.Key); !equal || err != nil {
		return equal, err
	}
	return c.equal(left.Value, right.Value)
}

func (c *valueComparison) options(left, right *Option) (bool, error) {
	if !left.present || !right.present {
		return left.present == right.present, nil
	}
	return c.equal(left.value, right.value)
}

func (c *valueComparison) results(left, right *Result) (bool, error) {
	lv, lt := left.Get()
	rv, rt := right.Get()
	if lt != rt {
		return false, nil
	}
	return c.equal(lv, rv)
}
