// This file is part of Gopher2600.
//
// Gopher2600 is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// Gopher2600 is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with Gopher2600.  If not, see <https://www.gnu.org/licenses/>.

package fpu

import "math"

func (fpu *FPU) FixedToFP(operand uint64, N int, fractionBits int, unsigned bool, nearest bool, fpscrControlled bool) uint64 {
	// page A2-59 of "ARMv7-M"
	var fpscr FPSCR

	if fpscrControlled {
		fpscr = fpu.Status
	} else {
		fpscr = fpu.StandardFPSCRValue()
	}

	if nearest {
		fpscr.SetRMode(FPRoundNearest)
	}

	var realOperand float64

	switch N {
	case 32:
		if unsigned {
			realOperand = math.Ldexp(
				float64(uint32(operand)), -fractionBits)
		} else {
			realOperand = math.Ldexp(
				float64(int32(operand)), -fractionBits)
		}

	case 64:
		if unsigned {
			realOperand = math.Ldexp(
				float64(operand), -fractionBits)
		} else {
			realOperand = math.Ldexp(
				float64(int64(operand)), -fractionBits)
		}

	default:
		panic("unsupported number of bits in FixedToFP()")
	}

	if realOperand == 0.0 {
		return fpu.FPZero(false, N)
	}

	return fpu.FPRound(realOperand, N, fpscr)
}

func (fpu *FPU) FPToFixed(operand uint64, N int, fractionBits int, unsigned bool, roundZero bool, fpscrControlled bool) uint64 {
	// page A2-58 to A2-59 of "ARMv7-M"

	// comments in quotation marks are taken from the psuedo code for FPToFixed()

	if N != 32 && N != 64 {
		panic("unsupported number of bits in FPToFixed()")
	}

	if fractionBits < 0 {
		panic("negative fractionBits in FPToFixed()")
	}

	var fpscr FPSCR
	if fpscrControlled {
		fpscr = fpu.Status
	} else {
		fpscr = fpu.StandardFPSCRValue()
	}

	if roundZero {
		fpscr.SetRMode(FPRoundZero)
	}

	typ, _, val := fpu.FPUnpack(operand, N, fpscr)

	// "For NaNs and infinities, FPUnpack() has produced a value that will round to the
	// required result of the conversion. Also, the value produced for infinities will
	// cause the conversion to overflow and signal an Invalid Operation floating-point
	// exception as required. NaNs must also generate such a floating-point exception"
	if typ == FPType_SNaN || typ == FPType_QNaN {
		fpu.FPProcessException(FPExc_InvalidOp, fpscr)
	}

	// "Scale value by specified number of fraction bits, then start rounding to an integer
	// and determine the rounding error"
	val = math.Ldexp(val, fractionBits)

	var intResult float64
	var roundingError float64

	if math.IsInf(val, 0) {
		intResult = val
		roundingError = 0
	} else {
		if math.IsNaN(val) {
			fpu.FPProcessException(FPExc_InvalidOp, fpscr)
			val = 0
		}

		intResult = math.Floor(val)
		roundingError = val - intResult
	}

	// apply rounding
	var roundUp bool

	switch fpscr.RMode() {
	case FPRoundNearest:
		roundUp = roundingError > 0.5 ||
			(roundingError == 0.5 &&
				math.Mod(math.Abs(intResult), 2.0) == 1.0)

	case FPRoundPlusInf:
		roundUp = roundingError != 0.0

	case FPRoundNegInf:
		roundUp = false

	case FPRoundZero:
		roundUp = roundingError != 0.0 && intResult < 0

	default:
		panic("unsupported rounding mode in FPToFixed()")
	}

	if roundUp {
		intResult++
	}

	// saturate results
	var result uint64
	var overflow bool

	switch N {
	case 32:
		if unsigned {
			switch {
			case intResult < 0:
				result = 0
				overflow = true
			case intResult >= math.Ldexp(1.0, 32):
				result = uint64((uint64(1) << 32) - 1)
				overflow = true
			default:
				result = uint64(uint32(intResult))
			}
		} else {
			switch {
			case intResult < -math.Ldexp(1.0, 31):
				result = uint64(uint32(1 << 31))
				overflow = true
			case intResult >= math.Ldexp(1.0, 31):
				result = uint64(uint32((1 << 31) - 1))
				overflow = true
			default:
				result = uint64(uint32(int32(intResult)))
			}
		}

	case 64:
		if unsigned {
			switch {
			case intResult < 0:
				result = 0
				overflow = true
			case intResult >= math.Ldexp(1.0, 64):
				result = ^uint64(0)
				overflow = true
			default:
				result = uint64(intResult)
			}
		} else {
			switch {
			case intResult < -math.Ldexp(1.0, 63):
				result = uint64(1 << 63)
				overflow = true
			case intResult >= math.Ldexp(1.0, 63):
				result = uint64((1 << 63) - 1)
				overflow = true
			default:
				result = uint64(int64(intResult))
			}
		}
	}

	// set exception flags if appropriate
	if overflow {
		fpu.FPProcessException(FPExc_InvalidOp, fpscr)
	} else if roundingError != 0.0 {
		fpu.FPProcessException(FPExc_Inexact, fpscr)
	}

	return result
}
