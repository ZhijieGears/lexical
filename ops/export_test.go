package ops

func (c *Collation) SortWithRules(rules string, values []string) ([]int, error) {
	t, err := c.build(rules)
	if err != nil {
		return nil, err
	}
	reorder, err := c.reorderRanges(t.settings.reorder)
	if err != nil {
		return nil, err
	}
	return (&collator{c: c, table: t.table, settings: t.settings, reorder: reorder}).sort(values), nil
}

func (c *Collation) AddRules(key, rules string) {
	c.ruleKeys[key] = true
	c.rules[key] = rules
}

func (c *Collation) TertiaryBefore(p, s, t uint32) uint32 { return c.elements.tertiaryBefore(p, s, t) }
