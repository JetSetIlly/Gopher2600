package sdlimgui

import (
	"fmt"
	"strconv"

	"github.com/jetsetilly/gopher2600/coprocessor"
	"github.com/jetsetilly/gopher2600/hardware/memory/cartridge/elf"
	"github.com/jetsetilly/gopher2600/hardware/memory/cartridge/mapper"
	"github.com/jetsetilly/imgui-go/v5"
)

const winPXESymbolsID = "PXE Symbols"

type winPXESymbols struct {
	debuggerWin
	img          *SdlImgui
	popupPalette *popupPalette

	optionColourOnly bool
	optionsHeight    float32
}

func newWinPXESymbols(img *SdlImgui) (window, error) {
	win := &winPXESymbols{
		img:          img,
		popupPalette: newPopupPalette(img),
	}
	return win, nil
}

func (win *winPXESymbols) init() {
}

// id should return a unique identifier for the window. note that the
// window title and any menu entry do not have to have the same value as
// the id() but it can.
func (win *winPXESymbols) id() string {
	return winPXESymbolsID
}

func (win *winPXESymbols) debuggerDraw() bool {
	if !win.debuggerOpen {
		return false
	}

	ef, ok := win.img.cache.VCS.Mem.Cart.GetCoProcBus().(coprocessor.CartCoProcELF)
	if !ok {
		return false
	}

	ok, origin := ef.PXE()
	if !ok {
		return false
	}

	imgui.SetNextWindowPosV(imgui.Vec2{X: 978, Y: 164}, imgui.ConditionFirstUseEver, imgui.Vec2{X: 0, Y: 0})
	imgui.SetNextWindowSizeV(imgui.Vec2{X: 551, Y: 589}, imgui.ConditionFirstUseEver)
	if imgui.BeginV(win.debuggerID(win.id()), &win.debuggerOpen, imgui.WindowFlagsNone) {
		if win.drawSymbolTable(ef, origin) {
			win.drawFilters()
		}
		win.popupPalette.draw()
	}

	win.debuggerGeom.update()
	imgui.End()

	return true
}

func (win *winPXESymbols) drawSymbolTable(ef coprocessor.CartCoProcELF, origin uint32) (ok bool) {
	bus, ok := ef.(mapper.CartStaticBus)
	if !ok {
		imgui.Text(lit("PXE memory not initialised"))
		return false
	}
	mem := bus.GetStatic()

	_, ok = mem.Read8bit(origin)
	if !ok {
		imgui.Text(lit("PXE memory not initialised"))
		return false
	}

	// there's no good way of determining whether there are any PXE symbols to display so we need to
	// be smart about how we call imgui.BeginTable()
	//
	// on the first iteration of the PXESymbols loop we call beginTable() and noting that it was
	// sucessful with the usingTable boolean. then at the end of the function we can either call
	// imgui.EndTable() or display the 'no symbols' text

	beginTable := func() bool {
		flgs := imgui.TableFlagsScrollY |
			imgui.TableFlagsSizingStretchSame |
			imgui.TableFlagsResizable

		sz := imgui.Vec2{
			Y: imguiRemainingWinHeight() - win.optionsHeight,
		}

		if imgui.BeginTableV("##pxesymbols", 3, flgs, sz, 0) {
			width := imgui.ContentRegionAvail().X

			imgui.TableSetupColumnV(lit("Symbol"), imgui.TableColumnFlagsPreferSortDescending, width*0.45, 0)
			if win.optionColourOnly {
				imgui.TableSetupColumnV(lit("Palette Index"), imgui.TableColumnFlagsPreferSortDescending, width*0.25, 0)
			} else {
				imgui.TableSetupColumnV(lit("Address"), imgui.TableColumnFlagsPreferSortDescending, width*0.25, 0)
			}
			imgui.TableSetupColumnV(lit("Value"), imgui.TableColumnFlagsNoSort, width*0.25, 0)

			imgui.TableSetupScrollFreeze(0, 1)
			imgui.TableHeadersRow()
			return true
		}
		return false
	}

	var usingTable bool

	defer func() {
		if usingTable {
			imgui.EndTable()
		} else {
			imgui.Spacing()
			imgui.Text(lit("No PXE symbols available"))
			ok = false
		}
	}()

	for e := range win.img.dbg.Disasm.Sym.PXESymbols {
		if !usingTable {
			usingTable = beginTable()
			if !usingTable {
				break
			}
		}

		isColour := e.Address >= elf.PXEPaletteOrigin && e.Address <= elf.PXEPaletteMemtop

		if win.optionColourOnly && !isColour {
			continue
		}

		address := origin + uint32(e.Address)
		v, available := mem.Read8bit(address)

		imgui.TableNextRow()
		if imgui.TableNextColumn() {
			imgui.AlignTextToFramePadding()
			imgui.Text(e.Symbol)
		}

		if imgui.TableNextColumn() {
			imgui.AlignTextToFramePadding()
			if win.optionColourOnly {
				imgui.Textf("%02x\n", e.Address-elf.PXEPaletteOrigin)
			} else {
				imgui.Textf("%04x\n", e.Address)
			}
		}

		// draw editable value in the next column. disable input if the pxe memory is not yet
		// available (the available flag is from the call to Read8bit() above)
		if imgui.TableNextColumn() {
			drawDisabled(!available, func() {
				s := fmt.Sprintf("%02x", v)
				if imguiHexInput(fmt.Sprintf("##pxesymbol%s", e.Symbol), 2, &s) {
					win.img.dbg.PushFunction(func() {
						if v, err := strconv.ParseUint(s, 16, 8); err == nil {
							win.img.commitStaticMemory(address, uint8(v))
						}
					})
				}

				const (
					swatchSize    = 0.5
					swatchPadding = 10
				)

				imgui.SameLineV(0, swatchPadding)
				if isColour {
					v &= 0xfe
					p := imgui.CursorPos()
					p.Y += imgui.CurrentStyle().FramePadding().Y
					imgui.SetCursorPos(p)
					if win.img.imguiTVColourSwatch(v, swatchSize) {
						win.popupPalette.request(&v, func() {
							win.img.commitStaticMemory(address, v)
						})
					}
				} else {
					imgui.Dummy(imgui.Vec2{X: imgui.FontSize()*swatchSize*2 + swatchPadding})
				}
			})
		}
	}

	return true
}

func (win *winPXESymbols) drawFilters() {
	win.optionsHeight = imguiMeasureHeight(func() {
		imgui.Spacing()
		imgui.Separator()
		imgui.Spacing()
		imgui.Checkbox(lit("Colour symbols only"), &win.optionColourOnly)
	})
}
