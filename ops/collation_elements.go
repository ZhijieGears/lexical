package ops

import (
	"slices"
	"sort"
)

// rootElements answers what ICU 78.1 CollationRootElements (collationrootelements.cpp) answers about the root table:
// which weights exist next to a weight, so that a tailoring can place its weights in the gaps.
type rootElements struct {
	primaries    []uint32
	secTers      map[uint32][]uint32
	secondaryCEs []uint32
	tertiaryCEs  []uint32
	hanFirst     uint32
	hanLast      uint32

	lastCommonSecondary, secondaryBoundary, tertiaryBoundary uint32
}

func newRootElements(all [][]uint64, hanFirst, hanLast uint32, d CollationData) rootElements {
	e := rootElements{
		secTers: map[uint32][]uint32{}, hanFirst: hanFirst, hanLast: hanLast,
		lastCommonSecondary: d.LastCommonSecondary, secondaryBoundary: d.SecondaryBoundary,
		tertiaryBoundary: d.TertiaryBoundary,
	}
	for _, ces := range all {
		for _, ce := range ces {
			p := uint32(ce >> 32)
			st := uint32(ce&0xffff0000) | uint32(ce&onlyTertiaryMask)
			switch {
			case p != 0:
				if p != mergeSeparatorP {
					e.primaries = append(e.primaries, p)
				}
				if st != commonSecAndTer {
					e.secTers[p] = append(e.secTers[p], st)
				}
			case st>>16 != 0:
				e.secondaryCEs = append(e.secondaryCEs, st)
			case st != 0:
				e.tertiaryCEs = append(e.tertiaryCEs, st)
			}
		}
	}
	sorted := func(l []uint32) []uint32 {
		slices.Sort(l)
		return slices.Compact(l)
	}
	e.primaries = sorted(e.primaries)
	for p, l := range e.secTers {
		e.secTers[p] = sorted(append(l, commonSecAndTer))
	}
	e.secondaryCEs, e.tertiaryCEs = sorted(e.secondaryCEs), sorted(e.tertiaryCEs)
	return e
}

var commonOnly = []uint32{commonSecAndTer}

func (e *rootElements) secTersOf(p uint32) []uint32 {
	if l, ok := e.secTers[p]; ok {
		return l
	}
	return commonOnly
}

func (e *rootElements) firstPrimary() uint32 { return e.primaries[0] }

func (e *rootElements) hanAfter(p uint32) uint32 {
	if p >= e.hanLast { // equivalent mutant: CONDITIONALS_BOUNDARY: after the last ideograph either bound leaves the same gap
		return 0
	}
	if p < e.hanFirst {
		return e.hanFirst
	}
	n := hanIndexOfPrimary(e.hanLast) + 1
	i := sort.Search(n, func(i int) bool { return hanPrimary(i) > p })
	return hanPrimary(i)
}

func (e *rootElements) hanBefore(p uint32) uint32 {
	if p <= e.hanFirst { // equivalent mutant: CONDITIONALS_BOUNDARY: before the first ideograph either bound leaves the same gap
		return 0
	}
	if p > e.hanLast {
		return e.hanLast
	}
	n := hanIndexOfPrimary(e.hanLast) + 1
	i := sort.Search(n, func(i int) bool { return hanPrimary(i) >= p })
	return hanPrimary(i - 1)
}

// equivalent mutant: ARITHMETIC_BASE, INVERT_NEGATIVES: it only bounds searches that end before the last ideograph
func hanIndexOfPrimary(p uint32) int {
	return int(p>>24-0xe0)*254*254 + int(p>>16&0xff-2)*254 + int(p>>8&0xff-2)
}

func (e *rootElements) primaryAfter(p uint32) uint32 {
	i := sort.Search(len(e.primaries), func(i int) bool { return e.primaries[i] > p })
	next := uint32(0xffffffff)
	if i < len(e.primaries) { // equivalent mutant: CONDITIONALS_BOUNDARY: no reset comes after the last listed primary
		next = e.primaries[i]
	}
	if h := e.hanAfter(p); h != 0 && h < next { // equivalent mutant: CONDITIONALS_BOUNDARY: no listed primary is a Han one
		next = h
	}
	return next
}

func (e *rootElements) primaryBefore(p uint32) uint32 {
	i := sort.Search(len(e.primaries), func(i int) bool { return e.primaries[i] >= p })
	var prev uint32
	if i > 0 { // equivalent mutant: CONDITIONALS_BOUNDARY: no reset comes before the first primary (ICU refuses one)
		prev = e.primaries[i-1]
	}
	if h := e.hanBefore(p); h > prev { // equivalent mutant: CONDITIONALS_BOUNDARY: no listed primary is a Han one
		prev = h
	}
	return prev
}

// firstCEWithPrimaryAtLeast is called with the start of a script group, a primary of the root list or one between them,
// never one of the implicit Han primaries.
func (e *rootElements) firstCEWithPrimaryAtLeast(p uint32) uint64 {
	if p == 0 {
		return 0
	}
	if _, ok := slices.BinarySearch(e.primaries, p); !ok {
		p = e.primaryAfter(p)
	}
	return uint64(p)<<32 | commonSecAndTer
}

func (e *rootElements) lastCEWithPrimaryBefore(p uint32) uint64 {
	if p == 0 {
		return 0
	}
	q := e.primaryBefore(p)
	l := e.secTersOf(q)
	return uint64(q)<<32 | uint64(l[len(l)-1])
}

func (e *rootElements) firstTertiaryCE() uint64  { return uint64(e.tertiaryCEs[0]) }
func (e *rootElements) lastTertiaryCE() uint64   { return uint64(e.tertiaryCEs[len(e.tertiaryCEs)-1]) }
func (e *rootElements) firstSecondaryCE() uint64 { return uint64(e.secondaryCEs[0]) }
func (e *rootElements) lastSecondaryCE() uint64 {
	return uint64(e.secondaryCEs[len(e.secondaryCEs)-1])
}

func (e *rootElements) secondaryBefore(p, s uint32) uint32 {
	list, prev := e.secondaryCEs, uint32(0)
	if p != 0 {
		list, prev = e.secTersOf(p), beforeWeight16
	}
	for _, st := range list {
		if st>>16 >= s {
			break
		}
		prev = st >> 16
	}
	return prev
}

func (e *rootElements) tertiaryBefore(p, s, t uint32) uint32 {
	var list []uint32
	var prev uint32
	switch {
	case p == 0 && s == 0:
		list, prev = e.tertiaryCEs, 0
	case p == 0:
		list, prev = e.secondaryCEs, beforeWeight16
	default:
		list, prev = e.secTersOf(p), beforeWeight16
	}
	st := s<<16 | t
	for _, x := range list {
		if x >= st {
			break
		}
		if x>>16 == s {
			prev = x
		}
	}
	return prev & 0xffff
}

func (e *rootElements) secondaryAfter(p, s uint32) uint32 {
	list, limit := e.secTersOf(p), e.secondaryBoundary
	if p == 0 {
		list, limit = e.secondaryCEs, 0x10000
	}
	for _, st := range list {
		if st>>16 > s {
			return st >> 16
		}
	}
	return limit
}

func (e *rootElements) tertiaryAfter(p, s, t uint32) uint32 {
	var list []uint32
	limit := e.tertiaryBoundary
	switch {
	case p == 0 && s == 0:
		list, limit = e.tertiaryCEs, 0x4000
	case p == 0:
		list = e.secondaryCEs
	default:
		list = e.secTersOf(p)
	}
	st := s<<16 | t
	for i := 0; ; {
		if list[i] > st {
			return list[i] & 0xffff
		}
		i++
		if i >= len(list) || list[i]>>16 > s {
			return limit
		}
	}
}
