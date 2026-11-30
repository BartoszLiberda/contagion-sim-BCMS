package gui

//required imports
import (
	"bytes"
	"image"
	"image/color"
	_ "image/png"
	"os"
	"strconv"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	ScreenWidth  = 960
	ScreenHeight = 600
	WorldSize    = 560
	AgentSize    = 2
	worldX       = 24
	worldY       = 20
	panelX       = 616
)

// Agent is the renderable view of an agent in simulation coordinates.
type Agent struct {
	X        int
	Y        int
	Infected bool
}

// State contains a snapshot of the simulation data needed to render one frame.
type State struct {
	Agents     []Agent
	Ticks      int
	Elapsed    time.Duration
	ModelName  string
	MapVisible bool
}

// GUI renders the shared simulation scene and status panel.
type GUI struct {
	fontFace   *text.GoTextFace
	titleFace  *text.GoTextFace
	agentImage *ebiten.Image
	mapImage   *ebiten.Image
}

// New loads the GUI font and creates reusable rendering resources.
func New(GridMap string) (*GUI, error) {
	fontSource, err := text.NewGoTextFaceSource(bytes.NewReader(fonts.MPlus1pRegular_ttf))
	if err != nil {
		return nil, err
	}
	file, err := os.Open(GridMap)
	if err != nil {
		return nil, err
	}

	img, _, err := image.Decode(file)
	if err != nil {
		_ = file.Close()
		return nil, err
	}

	if err := file.Close(); err != nil {
		return nil, err
	}
	agentImage := ebiten.NewImage(AgentSize, AgentSize)
	agentImage.Fill(color.White)

	return &GUI{
		fontFace:   &text.GoTextFace{Source: fontSource, Size: 20},
		titleFace:  &text.GoTextFace{Source: fontSource, Size: 26},
		agentImage: agentImage,
		mapImage:   ebiten.NewImageFromImage(img),
	}, nil
}

// Draw renders a simulation snapshot. The caller should not mutate state.Agents
// while this method is running.
func (g *GUI) Draw(screen *ebiten.Image, state State) {
	screen.Fill(color.RGBA{R: 13, G: 20, B: 28, A: 255})
	if state.MapVisible {
		Map := &ebiten.DrawImageOptions{}
		//resize from 2050x2050 to 560x560
		bounds := g.mapImage.Bounds()
		X := float64(WorldSize) / float64(bounds.Dx())
		Y := float64(WorldSize) / float64(bounds.Dy())
		Map.GeoM.Scale(X, Y)
		Map.GeoM.Translate(float64(worldX), float64(worldY))
		screen.DrawImage(g.mapImage, Map)
		vector.StrokeRect(screen, worldX, worldY, WorldSize, WorldSize, 1, color.RGBA{R: 48, G: 66, B: 77, A: 255}, false)
	}
	vector.FillRect(screen, panelX, 20, 320, 560, color.RGBA{R: 24, G: 35, B: 45, A: 255}, false)

	op := &ebiten.DrawImageOptions{}
	infectedCount := 0
	for _, agent := range state.Agents {
		op.GeoM.Reset()
		op.GeoM.Translate(float64(worldX+agent.X), float64(worldY+agent.Y))
		op.ColorScale.Reset()
		if agent.Infected {
			infectedCount++
			op.ColorScale.ScaleWithColor(color.RGBA{R: 255, G: 92, B: 92, A: 255})
		} else {
			op.ColorScale.ScaleWithColor(color.RGBA{R: 176, G: 205, B: 215, A: 255})
		}
		screen.DrawImage(g.agentImage, op)
	}

	g.drawText(screen, "CONTAGION", panelX+24, 42, g.titleFace, color.RGBA{R: 239, G: 246, B: 248, A: 255})
	g.drawText(screen, "SIMULATION", panelX+24, 70, g.titleFace, color.RGBA{R: 239, G: 246, B: 248, A: 255})
	g.drawText(screen, state.ModelName, panelX+24, 106, g.fontFace, color.RGBA{R: 133, G: 160, B: 172, A: 255})
	vector.FillRect(screen, panelX+24, 137, 272, 1, color.RGBA{R: 48, G: 66, B: 77, A: 255}, false)

	g.drawText(screen, "POPULATION", panelX+24, 160, g.fontFace, color.RGBA{R: 133, G: 160, B: 172, A: 255})
	g.drawText(screen, strconv.Itoa(len(state.Agents)), panelX+24, 190, g.titleFace, color.RGBA{R: 239, G: 246, B: 248, A: 255})

	g.drawText(screen, "INFECTED", panelX+24, 244, g.fontFace, color.RGBA{R: 133, G: 160, B: 172, A: 255})
	g.drawText(screen, strconv.Itoa(infectedCount), panelX+24, 274, g.titleFace, color.RGBA{R: 255, G: 110, B: 110, A: 255})
	g.drawText(screen, "SUSCEPTIBLE", panelX+160, 244, g.fontFace, color.RGBA{R: 133, G: 160, B: 172, A: 255})
	g.drawText(screen, strconv.Itoa(len(state.Agents)-infectedCount), panelX+160, 274, g.titleFace, color.RGBA{R: 188, G: 218, B: 224, A: 255})

	vector.StrokeRect(screen, panelX+24, 325, 10, 10, 1, color.RGBA{R: 255, G: 92, B: 92, A: 255}, false)
	g.drawText(screen, "Infected", panelX+44, 320, g.fontFace, color.RGBA{R: 220, G: 231, B: 235, A: 255})
	vector.StrokeRect(screen, panelX+160, 325, 10, 10, 1, color.RGBA{R: 176, G: 205, B: 215, A: 255}, false)
	g.drawText(screen, "Susceptible", panelX+180, 320, g.fontFace, color.RGBA{R: 220, G: 231, B: 235, A: 255})

	vector.FillRect(screen, panelX+24, 367, 272, 1, color.RGBA{R: 48, G: 66, B: 77, A: 255}, false)
	g.drawText(screen, "SIMULATION TIME", panelX+24, 390, g.fontFace, color.RGBA{R: 133, G: 160, B: 172, A: 255})
	g.drawText(screen, "TICKS", panelX+24, 420, g.fontFace, color.RGBA{R: 133, G: 160, B: 172, A: 255})
	g.drawText(screen, strconv.Itoa(state.Ticks), panelX+24, 446, g.titleFace, color.RGBA{R: 239, G: 246, B: 248, A: 255})
	g.drawText(screen, "ELAPSED", panelX+24, 490, g.fontFace, color.RGBA{R: 133, G: 160, B: 172, A: 255})
	g.drawText(screen, state.Elapsed.Truncate(time.Second).String(), panelX+24, 516, g.titleFace, color.RGBA{R: 239, G: 246, B: 248, A: 255})
}

// Layout returns the fixed logical size used by the GUI.
func (g *GUI) Layout(_, _ int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (g *GUI) drawText(screen *ebiten.Image, value string, x, y float64, face *text.GoTextFace, clr color.Color) {
	options := &text.DrawOptions{}
	options.GeoM.Translate(x, y)
	options.ColorScale.ScaleWithColor(clr)
	text.Draw(screen, value, face, options)
}
