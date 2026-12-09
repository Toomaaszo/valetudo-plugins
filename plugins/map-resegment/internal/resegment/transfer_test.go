package resegment

import "testing"

func makeRectRLE(x0, y0, x1, y1 int) []int {
	rle := make([]int, 0, (y1-y0+1)*3)
	w := x1 - x0 + 1
	for y := y0; y <= y1; y++ {
		rle = append(rle, x0, y, w)
	}
	return rle
}

func TestComputeSplitLine_HorizontalRooms(t *testing.T) {
	oldA := DecompressPixelsToSet(makeRectRLE(200, 100, 260, 149))
	oldB := DecompressPixelsToSet(makeRectRLE(200, 150, 260, 200))
	newSet := DecompressPixelsToSet(makeRectRLE(200, 100, 260, 200))

	pA, pB, ok := ComputeSplitLine(newSet, oldA, oldB, 5)
	if !ok {
		t.Fatalf("expected valid split line, got ok=false")
	}
	if pA.Y < 735 || pA.Y > 760 || pB.Y < 735 || pB.Y > 760 {
		t.Fatalf("expected horizontal split line around y=748, got pA=%+v pB=%+v", pA, pB)
	}
	if pA.X == pB.X {
		t.Fatalf("expected distinct X endpoints for horizontal split, got pA=%+v pB=%+v", pA, pB)
	}
}

func TestComputeSplitLine_DiagonalRooms(t *testing.T) {
	var rleA, rleB, rleNew []int
	for y := 100; y <= 200; y++ {
		for x := 100; x <= 200; x++ {
			rleNew = append(rleNew, x, y, 1)
			if x+y < 300 {
				rleA = append(rleA, x, y, 1)
			} else {
				rleB = append(rleB, x, y, 1)
			}
		}
	}
	oldA := DecompressPixelsToSet(rleA)
	oldB := DecompressPixelsToSet(rleB)
	newSet := DecompressPixelsToSet(rleNew)

	pA, pB, ok := ComputeSplitLine(newSet, oldA, oldB, 5)
	if !ok {
		t.Fatalf("expected valid diagonal split line")
	}
	if pA == pB {
		t.Fatalf("expected distinct endpoints, got %+v", pA)
	}
}

func TestComputeOverlaps_OrderAndFractions(t *testing.T) {
	oldSegs := []SegmentPixels{
		{ID: "16", Name: "Salon", CompressedPixels: makeRectRLE(10, 10, 30, 30)},
		{ID: "17", Name: "Kuchnia", CompressedPixels: makeRectRLE(31, 10, 50, 30)},
	}
	oldSets := []map[uint32]struct{}{
		DecompressPixelsToSet(oldSegs[0].CompressedPixels),
		DecompressPixelsToSet(oldSegs[1].CompressedPixels),
	}
	newSet := DecompressPixelsToSet(makeRectRLE(10, 10, 35, 30))

	matches := ComputeOverlaps(newSet, oldSegs, oldSets)
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(matches))
	}
	if matches[0].OldName != "Salon" {
		t.Fatalf("expected Salon first, got %s", matches[0].OldName)
	}
}

func TestClipRaySpan_PreservesSlope(t *testing.T) {
	mid := FloatPoint{X: 10, Y: 500}
	dir := FloatPoint{X: 0.6, Y: 0.8}
	tNeg, tPos := clipRaySpan(mid, dir, 500, 0, 1023)
	ax := mid.X - dir.X*tNeg
	ay := mid.Y - dir.Y*tNeg
	bx := mid.X + dir.X*tPos
	by := mid.Y + dir.Y*tPos

	if ax < -1e-6 || ay < -1e-6 || bx > 1023+1e-6 || by > 1023+1e-6 {
		t.Fatalf("clipped points out of bounds: (%v,%v)-(%v,%v)", ax, ay, bx, by)
	}
	cross := (ax-mid.X)*dir.Y - (ay-mid.Y)*dir.X
	if cross > 1e-6 || cross < -1e-6 {
		t.Fatalf("clipped line distorted slope, cross=%v", cross)
	}
}
