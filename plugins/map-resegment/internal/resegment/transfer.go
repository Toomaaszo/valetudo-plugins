package resegment

import (
	"math"
	"sort"
)

type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type FloatPoint struct {
	X float64
	Y float64
}

type VirtualWall struct {
	Points struct {
		PA Point `json:"pA"`
		PB Point `json:"pB"`
	} `json:"points"`
}

type RestrictedZone struct {
	Points struct {
		PA Point `json:"pA"`
		PB Point `json:"pB"`
		PC Point `json:"pC"`
		PD Point `json:"pD"`
	} `json:"points"`
	Type string `json:"type"`
}

type VirtualRestrictions struct {
	VirtualWalls    []VirtualWall    `json:"virtualWalls"`
	RestrictedZones []RestrictedZone `json:"restrictedZones"`
}

type SegmentPixels struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	CompressedPixels []int  `json:"compressedPixels"`
}

type RoomSnapshot struct {
	CreatedAt           string              `json:"created_at"`
	VendorMapID         int                 `json:"vendor_map_id"`
	PixelSize           int                 `json:"pixel_size"`
	SizeX               int                 `json:"size_x"`
	SizeY               int                 `json:"size_y"`
	Segments            []SegmentPixels     `json:"segments"`
	FloorPixels         []int               `json:"floor_pixels,omitempty"`
	VirtualRestrictions VirtualRestrictions `json:"virtual_restrictions"`
}

func PixelKey(x, y int) uint32 {
	return (uint32(x&0xFFFF) << 16) | uint32(y&0xFFFF)
}

func UnpackPixelKey(k uint32) (int, int) {
	return int(int16(k >> 16)), int(int16(k & 0xFFFF))
}

func DecompressPixelsToSet(compressed []int) map[uint32]struct{} {
	set := make(map[uint32]struct{})
	for i := 0; i+2 < len(compressed); i += 3 {
		xStart := compressed[i]
		y := compressed[i+1]
		count := compressed[i+2]
		for j := 0; j < count; j++ {
			set[PixelKey(xStart+j, y)] = struct{}{}
		}
	}
	return set
}

func CountCompressedPixels(compressed []int) int {
	total := 0
	for i := 0; i+2 < len(compressed); i += 3 {
		total += compressed[i+2]
	}
	return total
}

type OverlapMatch struct {
	OldIndex int
	OldID    string
	OldName  string
	Overlap  int
	FracNew  float64
	FracOld  float64
}

func ComputeOverlaps(newSet map[uint32]struct{}, oldSegs []SegmentPixels, oldSets []map[uint32]struct{}) []OverlapMatch {
	matches := make([]OverlapMatch, 0)
	newLen := len(newSet)
	if newLen == 0 {
		return matches
	}
	for idx, oldSeg := range oldSegs {
		oldSet := oldSets[idx]
		oldLen := len(oldSet)
		if oldLen == 0 {
			continue
		}
		overlap := 0
		if newLen <= oldLen {
			for k := range newSet {
				if _, ok := oldSet[k]; ok {
					overlap++
				}
			}
		} else {
			for k := range oldSet {
				if _, ok := newSet[k]; ok {
					overlap++
				}
			}
		}
		if overlap > 0 {
			matches = append(matches, OverlapMatch{
				OldIndex: idx,
				OldID:    oldSeg.ID,
				OldName:  oldSeg.Name,
				Overlap:  overlap,
				FracNew:  float64(overlap) / float64(newLen),
				FracOld:  float64(overlap) / float64(oldLen),
			})
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Overlap > matches[j].Overlap
	})
	return matches
}

func ComputeSplitLine(newSet, oldA, oldB map[uint32]struct{}, pixelSize int) (Point, Point, bool) {
	if pixelSize <= 0 {
		pixelSize = 5
	}

	var ptsA, ptsB []FloatPoint
	minX, maxX := math.MaxFloat64, -math.MaxFloat64
	minY, maxY := math.MaxFloat64, -math.MaxFloat64

	for k := range newSet {
		x, y := UnpackPixelKey(k)
		fx, fy := float64(x), float64(y)
		if fx < minX {
			minX = fx
		}
		if fx > maxX {
			maxX = fx
		}
		if fy < minY {
			minY = fy
		}
		if fy > maxY {
			maxY = fy
		}
		_, inA := oldA[k]
		_, inB := oldB[k]
		if inA && !inB {
			ptsA = append(ptsA, FloatPoint{fx, fy})
		} else if inB && !inA {
			ptsB = append(ptsB, FloatPoint{fx, fy})
		}
	}

	if len(ptsA) < 10 || len(ptsB) < 10 {
		return Point{}, Point{}, false
	}

	var boundaryPts []FloatPoint
	for _, a := range ptsA {
		ax, ay := int(a.X), int(a.Y)
		found := false
		for dx := -3; dx <= 3 && !found; dx++ {
			for dy := -3; dy <= 3; dy++ {
				if dx*dx+dy*dy > 10 {
					continue
				}
				nk := PixelKey(ax+dx, ay+dy)
				if _, ok := oldB[nk]; ok {
					if _, inNew := newSet[nk]; inNew {
						boundaryPts = append(boundaryPts, FloatPoint{
							X: (a.X + float64(ax+dx)) * 0.5,
							Y: (a.Y + float64(ay+dy)) * 0.5,
						})
						found = true
						break
					}
				}
			}
		}
	}

	centA := centroid(ptsA)
	centB := centroid(ptsB)
	sepX := centB.X - centA.X
	sepY := centB.Y - centA.Y
	sepNorm := math.Hypot(sepX, sepY)
	if sepNorm < 1e-6 {
		return Point{}, Point{}, false
	}

	var mid FloatPoint
	var dir FloatPoint

	if len(boundaryPts) >= 4 {
		mid = centroid(boundaryPts)
		var sxx, syy, sxy float64
		for _, p := range boundaryPts {
			dx := p.X - mid.X
			dy := p.Y - mid.Y
			sxx += dx * dx
			syy += dy * dy
			sxy += dx * dy
		}
		invN := 1.0 / float64(len(boundaryPts))
		sxx *= invN
		syy *= invN
		sxy *= invN
		trace := sxx + syy
		diff := sxx - syy
		disc := math.Hypot(diff, 2*sxy)
		lambda1 := 0.5 * (trace + disc)
		if lambda1 > 4.0 {
			vx, vy := sxy, lambda1-sxx
			if math.Hypot(vx, vy) < 1e-6 {
				vx, vy = lambda1-syy, sxy
			}
			vNorm := math.Hypot(vx, vy)
			if vNorm > 1e-6 {
				dir = FloatPoint{X: vx / vNorm, Y: vy / vNorm}
			}
		}
	} else {
		mid = FloatPoint{
			X: (centA.X + centB.X) * 0.5,
			Y: (centA.Y + centB.Y) * 0.5,
		}
	}

	if math.Hypot(dir.X, dir.Y) < 1e-6 {
		dir = FloatPoint{
			X: -sepY / sepNorm,
			Y: sepX / sepNorm,
		}
	}

	if !verifySeparation(ptsA, ptsB, mid, dir) {
		altMid := FloatPoint{X: (centA.X + centB.X) * 0.5, Y: (centA.Y + centB.Y) * 0.5}
		altDir := FloatPoint{X: -sepY / sepNorm, Y: sepX / sepNorm}
		if verifySeparation(ptsA, ptsB, altMid, altDir) {
			mid = altMid
			dir = altDir
		} else {
			return Point{}, Point{}, false
		}
	}

	span := math.Max(maxX-minX, maxY-minY) + 30.0
	if span < 50 {
		span = 50
	}

	tNeg, tPos := clipRaySpan(mid, dir, span, 0, 1023)
	ax := mid.X - dir.X*tNeg
	ay := mid.Y - dir.Y*tNeg
	bx := mid.X + dir.X*tPos
	by := mid.Y + dir.Y*tPos

	pA := Point{
		X: int(math.Round(ax * float64(pixelSize))),
		Y: int(math.Round(ay * float64(pixelSize))),
	}
	pB := Point{
		X: int(math.Round(bx * float64(pixelSize))),
		Y: int(math.Round(by * float64(pixelSize))),
	}

	if pA.X == pB.X && pA.Y == pB.Y {
		return Point{}, Point{}, false
	}
	return pA, pB, true
}

func clipRaySpan(mid, dir FloatPoint, maxSpan, minCoord, maxCoord float64) (float64, float64) {
	tPos := maxSpan
	tNeg := maxSpan

	if math.Abs(dir.X) > 1e-9 {
		if dir.X > 0 {
			if d := (maxCoord - mid.X) / dir.X; d < tPos {
				tPos = d
			}
			if d := (mid.X - minCoord) / dir.X; d < tNeg {
				tNeg = d
			}
		} else {
			if d := (minCoord - mid.X) / dir.X; d < tPos {
				tPos = d
			}
			if d := (mid.X - maxCoord) / dir.X; d < tNeg {
				tNeg = d
			}
		}
	}

	if math.Abs(dir.Y) > 1e-9 {
		if dir.Y > 0 {
			if d := (maxCoord - mid.Y) / dir.Y; d < tPos {
				tPos = d
			}
			if d := (mid.Y - minCoord) / dir.Y; d < tNeg {
				tNeg = d
			}
		} else {
			if d := (minCoord - mid.Y) / dir.Y; d < tPos {
				tPos = d
			}
			if d := (mid.Y - maxCoord) / dir.Y; d < tNeg {
				tNeg = d
			}
		}
	}

	if tPos < 0 {
		tPos = 0
	}
	if tNeg < 0 {
		tNeg = 0
	}
	return tNeg, tPos
}

func verifySeparation(ptsA, ptsB []FloatPoint, mid, dir FloatPoint) bool {
	nx, ny := -dir.Y, dir.X
	posA, negA := 0, 0
	for _, p := range ptsA {
		if (p.X-mid.X)*nx+(p.Y-mid.Y)*ny >= 0 {
			posA++
		} else {
			negA++
		}
	}
	posB, negB := 0, 0
	for _, p := range ptsB {
		if (p.X-mid.X)*nx+(p.Y-mid.Y)*ny >= 0 {
			posB++
		} else {
			negB++
		}
	}
	sameSide := (posA*posB + negA*negB)
	oppSide := (posA*negB + negA*posB)
	total := len(ptsA) * len(ptsB)
	return total > 0 && float64(oppSide) >= 0.70*float64(total) && oppSide > sameSide*2
}

func centroid(pts []FloatPoint) FloatPoint {
	var sx, sy float64
	for _, p := range pts {
		sx += p.X
		sy += p.Y
	}
	n := float64(len(pts))
	return FloatPoint{X: sx / n, Y: sy / n}
}
