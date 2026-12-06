package inhopgiay

import "math"

// BoxSpec mô tả thông số kỹ thuật 3 chiều (mm) và định lượng giấy GSM của hộp giấy.
type BoxSpec struct {
	LengthMM float64
	WidthMM  float64
	HeightMM float64
	GSM      float64
}

// FlatSheetAreaM2 tính diện tích khổ trải ước tính (m2) gồm tai dán 15mm và nắp gài.
func (b BoxSpec) FlatSheetAreaM2() float64 {
	flatW := 2*(b.LengthMM+b.WidthMM) + 15.0
	flatH := b.HeightMM + 2*(0.75*b.WidthMM) + 30.0
	return math.Round((flatW*flatH/1_000_000.0)*10000) / 10000
}

// UnitWeightGrams tính trọng lượng phôi giấy tịnh (gram/hộp) phục vụ kiểm định KCS.
func (b BoxSpec) UnitWeightGrams() float64 {
	return math.Round(b.FlatSheetAreaM2()*b.GSM*100) / 100
}
