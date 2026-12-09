package graph

import (
	mapset "github.com/deckarep/golang-set/v3"
)

type Point struct {
	Name  string
	Pos   *Position
	Edges []Edge
}

type Position struct {
	X int
	Y int
}

type Edge interface {
	Trace(index PointIndex, visited mapset.Set[string]) *Position
}

type Reference struct {
	To     string
	Offset *Position
}

func (r Reference) Trace(index PointIndex, visited mapset.Set[string]) *Position {
	other := index[r.To]
	if other == nil {
		return nil
	}
	otherLoc := index.GetLocation(other, visited)
	if otherLoc == nil {
		return nil
	}
	// fmt.Printf("\t%s, %d,%d\n", r.To, otherLoc.X+r.Offset.X, otherLoc.Y+r.Offset.Y)
	return &Position{
		otherLoc.X + r.Offset.X,
		otherLoc.Y + r.Offset.Y,
	}
}

type Bisection struct {
	A string
	C string
}

func (b Bisection) Trace(index PointIndex, visited mapset.Set[string]) *Position {
	otherA := index[b.A]
	if otherA == nil {
		return nil
	}
	otherC := index[b.C]
	if otherC == nil {
		return nil
	}

	aLoc := index.GetLocation(otherA, visited)
	if aLoc == nil {
		return nil
	}

	cLoc := index.GetLocation(otherC, visited)
	if cLoc == nil {
		return nil
	}
	// fmt.Printf("\t%s-*-%s, %d,%d\n", b.A, b.C, (cLoc.X-aLoc.X)/2, (cLoc.Y-aLoc.Y)/2)
	return &Position{
		(cLoc.X + aLoc.X) / 2,
		(cLoc.Y + aLoc.Y) / 2,
	}
}

type Neighbor struct {
	B string
	C string
}

func (n Neighbor) Trace(index PointIndex, visited mapset.Set[string]) *Position {
	otherB := index[n.B]
	if otherB == nil {
		return nil
	}
	otherC := index[n.C]
	if otherC == nil {
		return nil
	}

	bLoc := index.GetLocation(otherB, visited)
	if bLoc == nil {
		return nil
	}

	cLoc := index.GetLocation(otherC, visited)
	if cLoc == nil {
		return nil
	}

	return &Position{
		cLoc.X*2 - bLoc.X,
		cLoc.Y*2 - cLoc.X,
	}
}
