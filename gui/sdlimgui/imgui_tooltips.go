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

package sdlimgui

import (
	"strings"

	"github.com/jetsetilly/imgui-go/v5"
)

var tooltipColor = imgui.Vec4{X: 0.08, Y: 0.08, Z: 0.08, W: 1.0}
var tooltipBorder = imgui.Vec4{X: 0.03, Y: 0.03, Z: 0.03, W: 1.0}

type tooltips interface {
	imguiTooltipSimple(tooltip string)
	imguiTooltip(f func(), hoverTest bool)
}

// shows tooltip on hover of the previous imgui digest/group. useful for simple
// tooltips.
func (img *SdlImgui) imguiTooltipSimple(tooltip string) {
	var displayed bool

	// split string on newline and display with separate calls to imgui.Text()
	tooltip = strings.TrimSpace(tooltip)
	if tooltip != "" && imgui.IsItemHovered() {
		displayed = true

		if img.prefs.showTooltips.Get().(bool) || imgui.CurrentIO().KeyCtrlPressed() {
			imgui.PushStyleColor(imgui.StyleColorPopupBg, tooltipColor)
			imgui.PushStyleColor(imgui.StyleColorBorder, tooltipBorder)
			imgui.PushFont(img.fonts.smallerGui)

			const maxLineLength = 50

			imgui.BeginTooltip()
			for _, t := range wrapText(tooltip, maxLineLength) {
				imgui.Text(t)
			}
			imgui.EndTooltip()

			imgui.PopFont()
			imgui.PopStyleColorV(2)
		}
	}

	img.tooltipIndicator = displayed || img.tooltipIndicator
}

// shows tooltip that require more complex formatting than a single string.
//
// the hoverTest argument says that the tooltip should be displayed only
// when the last imgui widget/group is being hovered over with the mouse. if
// this argument is false then it implies that the decision to show the tooltip
// has already been made by the calling function.
func (img *SdlImgui) imguiTooltip(f func(), hoverTest bool) {
	var displayed bool

	if !hoverTest || imgui.IsItemHovered() {
		displayed = true

		if img.prefs.showTooltips.Get().(bool) || imgui.CurrentIO().KeyCtrlPressed() {
			imgui.PushStyleColor(imgui.StyleColorPopupBg, tooltipColor)
			imgui.PushStyleColor(imgui.StyleColorBorder, tooltipBorder)
			imgui.PushFont(img.fonts.smallerGui)

			imgui.BeginTooltip()
			f()
			imgui.EndTooltip()

			imgui.PopFont()
			imgui.PopStyleColorV(2)
		}
	}

	img.tooltipIndicator = displayed || img.tooltipIndicator
}

func wrapText(text string, width int) []string {
	var lines []string
	line := ""

	for word := range strings.FieldsSeq(text) {
		if len(line) > 0 && len(line)+1+len(word) > width {
			lines = append(lines, line)
			line = ""
		}

		if line != "" {
			line += " "
		}
		line += word
	}

	if line != "" {
		lines = append(lines, line)
	}

	return lines
}
