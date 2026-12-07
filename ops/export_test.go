package ops

// SortWithRules sorts values by a collation built from rules over the root, as ICU's RuleBasedCollator does.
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

// AddRules adds a collation type with these rules to c, as if its package held them.
func (c *Collation) AddRules(key, rules string) {
	c.ruleKeys[key] = true
	c.rules[key] = rules
}

// TertiaryBefore is the tertiary weight the root has just below p, s, t (ICU's CollationRootElements::getTertiaryBefore).
func (c *Collation) TertiaryBefore(p, s, t uint32) uint32 { return c.elements.tertiaryBefore(p, s, t) }
