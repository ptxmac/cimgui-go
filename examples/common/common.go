// Package common contains code commonly used in the examples section of cimgui-go.
package common

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"os"
	"strings"

	cte "github.com/AllenDang/cimgui-go/ImGuiColorTextEdit"
	"github.com/AllenDang/cimgui-go/backend"
	"github.com/AllenDang/cimgui-go/imgui"
	"github.com/AllenDang/cimgui-go/imguizmo"
	_ "github.com/AllenDang/cimgui-go/imguizmo"
	_ "github.com/AllenDang/cimgui-go/immarkdown"
	_ "github.com/AllenDang/cimgui-go/imnodes"
	_ "github.com/AllenDang/cimgui-go/impl/opengl3"
	"github.com/AllenDang/cimgui-go/implot"
	"github.com/AllenDang/cimgui-go/utils"
)

var (
	showDemoWindow bool
	value1         int32
	value2         int32
	value3         int32
	values         [2]int32 = [2]int32{value1, value2}
	content        string   = "Let me try"
	r              float32
	g              float32
	b              float32
	a              float32
	color4         [4]float32 = [4]float32{r, g, b, a}
	selected       bool
	//go:embed test.jpeg
	imgData    []byte
	img        *image.RGBA
	texture    *backend.Texture
	barValues  []int64
	textEditor *cte.TextEditor
	emojiFont  *imgui.Font
	emojiSize  float32 = 24
	emojiWorkingSizeValues []float32
)

// Initialize prepares global variables. Call before anything related to backend.
func Initialize() {
	imgImage, _, _ := image.Decode(bytes.NewReader(imgData))
	img = backend.ImageToRgba(imgImage)

	for i := 0; i < 10; i++ {
		barValues = append(barValues, int64(i+1))
	}
}

func InputTextCallback(data imgui.InputTextCallbackData) int {
	fmt.Println("got call back")
	return 0
}

func AfterCreateContext() {
	setupEmojiFont()
	texture = backend.NewTextureFromRgba(img)
	implot.CreateContext()
	textEditor = cte.NewTextEditor()
	textEditor.SetLanguageDefinition(cte.Cpp)
	textEditor.SetText(`// Colorize a C++ file
#include <iostream>
ImGui::Text("Hello World")`)
}

func BeforeDestroyContext() {
	implot.DestroyContext()
}

func Loop() {
	imgui.ClearSizeCallbackPool()
	imguizmo.BeginFrame()
	ShowWidgetsDemo()
	ShowPictureLoadingDemo()
	ShowImPlotDemo()
	ShowGizmoDemo()
	ShowCTEDemo()
}

func ShowWidgetsDemo() {
	if showDemoWindow {
		imgui.ShowDemoWindowV(&showDemoWindow)
	}

	imgui.SetNextWindowSizeV(imgui.NewVec2(300, 300), imgui.CondOnce)

	imgui.SetNextWindowSizeConstraintsV(imgui.Vec2{300, 300}, imgui.Vec2{500, 500}, func(data *imgui.SizeCallbackData) {
	}, 0)

	imgui.Begin("Window 1")
	if emojiFont != nil {
		emojiWorkingSizeValues = emojiCollectWorkingSizes(16, 48)
		if len(emojiWorkingSizeValues) > 0 {
			emojiSize = emojiWorkingSizeValues[emojiNearestSizeIndex(emojiSize)]
		}
	}
	if imgui.ButtonV("Click Me", imgui.NewVec2(80, 20)) {
		fmt.Println("Button clicked")
	}
	imgui.TextUnformatted("Unformatted text")
	if len(emojiWorkingSizeValues) > 0 {
		currentIdx := emojiNearestSizeIndex(emojiSize)
		if imgui.SliderInt("Emoji size", &currentIdx, 0, int32(len(emojiWorkingSizeValues)-1)) {
			emojiSize = emojiWorkingSizeValues[currentIdx]
		}
	} else {
		imgui.SliderFloat("Emoji size", &emojiSize, 20, 40)
	}
	imgui.Text(fmt.Sprintf("Current emoji size: %.1f", emojiSize))
	if emojiFont != nil {
		imgui.Text(fmt.Sprintf("Working sizes (auto probe): %s", formatEmojiSizeValues(emojiWorkingSizeValues)))
	}
	if emojiFont != nil {
		// Apple Color Emoji can disappear at non-strike sizes; keep rendering at the baked size.
		imgui.PushFont(emojiFont, emojiSize)
		imgui.TextUnformatted("😀 🚀 🍕 🧠 🎉")
		imgui.PopFont()
	} else {
		imgui.TextUnformatted("[emoji font unavailable]")
	}
	imgui.Checkbox("Show demo window", &showDemoWindow)
	if imgui.BeginCombo("Combo", "Combo preview") {
		imgui.SelectableBoolPtr("Item 1", &selected)
		imgui.SelectableBool("Item 2")
		imgui.SelectableBool("Item 3")
		imgui.EndCombo()
	}

	if imgui.RadioButtonBool("Radio button1", selected) {
		selected = true
	}

	imgui.SameLine()

	if imgui.RadioButtonBool("Radio button2", !selected) {
		selected = false
	}

	imgui.InputTextWithHint("Name", "write your name here", &content, 0, InputTextCallback)
	imgui.Text(content)
	imgui.SliderInt("Slider int", &value3, 0, 100)
	imgui.DragInt("Drag int", &value1)
	imgui.DragInt2("Drag int2", &values)
	value1 = values[0]
	imgui.ColorEdit4("Color Edit3", &color4)
	imgui.End()
}

func setupEmojiFont() {
	io := imgui.CurrentIO()
	fonts := io.Fonts()

	// Keep normal UI text behavior by explicitly adding the default font.
	defaultCfg := imgui.NewFontConfig()
	defaultFont := fonts.AddFontDefaultVectorV(defaultCfg)
	io.SetFontDefault(defaultFont)

	const emojiFontPath = "/System/Library/Fonts/Apple Color Emoji.ttc"
	if _, err := os.Stat(emojiFontPath); err != nil {
		fmt.Printf("emoji font setup skipped: %s not found: %v\n", emojiFontPath, err)
		return
	}

	emojiConfig := imgui.NewFontConfig()
	emojiConfig.SetMergeMode(false)
	emojiConfig.SetFontNo(0)
	emojiConfig.SetFontLoaderFlags(uint32(imgui.FreeTypeLoaderFlagsLoadColor | imgui.FreeTypeLoaderFlagsBitmap))

	builder := imgui.NewFontGlyphRangesBuilder()
	defer builder.Destroy()
	emojiCodepoints := []imgui.Wchar{
		0x1F600, // grinning face
		0x1F680, // rocket
		0x1F355, // pizza
		0x1F9E0, // brain
		0x1F389, // party popper
	}
	for _, cp := range emojiCodepoints {
		builder.AddChar(cp)
	}
	emojiRanges := imgui.NewGlyphRange()
	defer emojiRanges.Destroy()
	builder.BuildRanges(emojiRanges)

	emojiFont = fonts.AddFontFromFileTTFV(emojiFontPath, 24, emojiConfig, emojiRanges.Data())
	if emojiFont == nil {
		fmt.Printf("emoji font setup failed: could not load %s (freetype color font support may be unavailable)\n", emojiFontPath)
		return
	}
	fmt.Printf(
		"emoji font setup loaded: %s (font count: %d, glyphs: 😀=%v 🚀=%v 🍕=%v)\n",
		emojiFontPath,
		fonts.FontCount(),
		emojiFont.IsGlyphInFont(0x1F600),
		emojiFont.IsGlyphInFont(0x1F680),
		emojiFont.IsGlyphInFont(0x1F355),
	)
	emojiWorkingSizeValues = emojiCollectWorkingSizes(16, 48)
	if len(emojiWorkingSizeValues) > 0 {
		emojiSize = emojiWorkingSizeValues[emojiNearestSizeIndex(emojiSize)]
	}
}

func emojiWorksAtSize(size float32) bool {
	if emojiFont == nil {
		return false
	}
	// U+1F600 grinning face
	baked := emojiFont.FontBaked(size)
	if baked == nil {
		return false
	}
	return emojiGlyphDrawable(baked.FindGlyphNoFallback(0x1F600)) &&
		emojiGlyphDrawable(baked.FindGlyphNoFallback(0x1F680)) &&
		emojiGlyphDrawable(baked.FindGlyphNoFallback(0x1F355))
}

func formatEmojiSizeValues(values []float32) string {
	if len(values) == 0 {
		return "(none in range)"
	}
	out := make([]string, 0, len(values))
	for _, s := range values {
		out = append(out, fmt.Sprintf("%.0f", s))
	}
	return strings.Join(out, ", ")
}

func emojiNearestSizeIndex(size float32) int32 {
	if len(emojiWorkingSizeValues) == 0 {
		return 0
	}
	bestIdx := 0
	bestDiff := float32(1e9)
	for i, s := range emojiWorkingSizeValues {
		d := s - size
		if d < 0 {
			d = -d
		}
		if d < bestDiff {
			bestDiff = d
			bestIdx = i
		}
	}
	return int32(bestIdx)
}

func emojiCollectWorkingSizes(minSize, maxSize int) []float32 {
	var out []float32
	for s := minSize; s <= maxSize; s++ {
		if emojiWorksAtSize(float32(s)) {
			out = append(out, float32(s))
		}
	}
	return out
}

func emojiGlyphDrawable(g *imgui.FontGlyph) bool {
	if g == nil || g.CData == nil {
		return false
	}
	// Require non-zero metrics and non-zero atlas UV area.
	if g.Visible() == 0 || g.AdvanceX() <= 0 {
		return false
	}
	if g.X1() <= g.X0() || g.Y1() <= g.Y0() {
		return false
	}
	if g.U1() <= g.U0() || g.V1() <= g.V0() {
		return false
	}
	return true
}

func ShowPictureLoadingDemo() {
	// demo of showing a picture
	basePos := imgui.MainViewport().Pos()
	imgui.SetNextWindowPosV(imgui.NewVec2(basePos.X+60, 600), imgui.CondOnce, imgui.NewVec2(0, 0))
	imgui.Begin("Image")
	imgui.Text(fmt.Sprintf("pointer = %v", texture.ID))
	imgui.ImageWithBgV(texture.ID, imgui.NewVec2(float32(texture.Width), float32(texture.Height)), imgui.NewVec2(0, 0), imgui.NewVec2(1, 1), imgui.NewVec4(0, 0, 0, 0), imgui.NewVec4(1, 1, 1, 1))
	imgui.End()
}

func ShowImPlotDemo() {
	basePos := imgui.MainViewport().Pos()
	imgui.SetNextWindowPosV(imgui.NewVec2(basePos.X+400, basePos.Y+60), imgui.CondOnce, imgui.NewVec2(0, 0))
	imgui.SetNextWindowSizeV(imgui.NewVec2(500, 300), imgui.CondOnce)
	imgui.Begin("Plot window")
	if implot.BeginPlotV("Plot", imgui.NewVec2(-1, -1), 0) {
		implot.PlotBarsS64PtrInt("Bar", utils.SliceToPtr(barValues), int32(len(barValues)))
		implot.PlotLineS64PtrInt("Line", utils.SliceToPtr(barValues), int32(len(barValues)))
		implot.EndPlot()
	}
	imgui.End()
}

func ShowCTEDemo() {
	basePos := imgui.MainViewport().Pos()
	imgui.SetNextWindowPosV(imgui.NewVec2(basePos.X+800, basePos.Y+260), imgui.CondOnce, imgui.NewVec2(0, 0))
	imgui.SetNextWindowSizeV(imgui.NewVec2(250, 400), imgui.CondOnce)
	imgui.Begin("Color Text Edit")

	if textEditor.Render("Color Text Edit") {
	}

	imgui.End()
}

func Image() *image.RGBA {
	return img
}
