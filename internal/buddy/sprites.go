package buddy

// speciesDef is the single definition of a species: its name and its
// animation frames (each frame is a slice of lines). The table order
// is the species order companions roll from.
type speciesDef struct {
	name   string
	frames [][]string
}

var speciesDefs = []speciesDef{
	{name: "duck", frames: [][]string{
		{
			`    __      `,
			`  <(o )___  `,
			`   (  ._>   `,
			`    ` + "`" + `--'    `,
		},
		{
			`    __      `,
			`  <(o )___  `,
			`   (  ._>   `,
			`    ` + "`" + `--'~   `,
		},
		{
			`    __      `,
			`  <(o )___  `,
			`   (  .__>  `,
			`    ` + "`" + `--'    `,
		},
	}},
	{name: "cat", frames: [][]string{
		{
			`   /\_/\    `,
			`  ( o   o)  `,
			`  (  w  )   `,
			`  (")_(")   `,
		},
		{
			`   /\_/\    `,
			`  ( o   o)  `,
			`  (  w  )   `,
			`  (")_(")~  `,
		},
	}},
	{name: "ghost", frames: [][]string{
		{
			`   .----.   `,
			`  / o  o \  `,
			`  |      |  `,
			"  ~`~``~`~  ",
		},
		{
			`   .----.   `,
			`  / o  o \  `,
			`  |      |  `,
			"  `~`~~`~`  ",
		},
	}},
	{name: "robot", frames: [][]string{
		{
			`   .[||].   `,
			`  [ o  o ]  `,
			`  [ ==== ]  `,
			"  `------'  ",
		},
		{
			`   .[||].   `,
			`  [ o  o ]  `,
			`  [ -==- ]  `,
			"  `------'  ",
		},
	}},
	{name: "owl", frames: [][]string{
		{
			`   /\  /\   `,
			`  ((o)(o))  `,
			`  (  ><  )  `,
			"   `----'   ",
		},
		{
			`   /\  /\   `,
			`  ((o)(o))  `,
			`  (  ><  )  `,
			`   .----.   `,
		},
	}},
	{name: "blob", frames: [][]string{
		{
			`   .----.   `,
			`  ( o  o )  `,
			`  (      )  `,
			"   `----'   ",
		},
		{
			`  .------.  `,
			` (  o  o  ) `,
			` (        ) `,
			"  `------'  ",
		},
	}},
	{name: "dragon", frames: [][]string{
		{
			`  /^\  /^\  `,
			` <  o  o  > `,
			` (   ~~   ) `,
			"  `-vvvv-'  ",
		},
		{
			`  /^\  /^\  `,
			` <  o  o  > `,
			` (        ) `,
			"  `-vvvv-'  ",
		},
	}},
	{name: "penguin", frames: [][]string{
		{
			`  .---.     `,
			`  (o>o)     `,
			` /(   )\    `,
			"  `---'     ",
		},
		{
			`  .---.     `,
			`  (o>o)     `,
			` |(   )|    `,
			"  `---'     ",
		},
	}},
	{name: "snail", frames: [][]string{
		{
			` o    .--.  `,
			`  \  ( @ )  `,
			`   \_` + "`" + `--'   `,
			`  ~~~~~~~   `,
		},
		{
			`  o   .--.  `,
			`  |  ( @ )  `,
			`   \_` + "`" + `--'   `,
			`  ~~~~~~~   `,
		},
	}},
	{name: "mushroom", frames: [][]string{
		{
			` .-o-OO-o-. `,
			`(__________)`,
			`   |o  o|   `,
			`   |____|   `,
		},
		{
			` .-O-oo-O-. `,
			`(__________)`,
			`   |o  o|   `,
			`   |____|   `,
		},
	}},
	{name: "octopus", frames: [][]string{
		{
			`   .----.   `,
			`  ( o  o )  `,
			`  (______)  `,
			`  /\/\/\/\  `,
		},
		{
			`   .----.   `,
			`  ( o  o )  `,
			`  (______)  `,
			`  \/\/\/\/  `,
		},
	}},
	{name: "cactus", frames: [][]string{
		{
			` n  ____  n `,
			` | |o  o| | `,
			` |_|    |_| `,
			`   |    |   `,
		},
		{
			`    ____    `,
			` n |o  o| n `,
			` |_|    |_| `,
			`   |    |   `,
		},
	}},
}

// sprites maps species to animation frames.
var sprites = speciesSprites()

func speciesNames() []string {
	names := make([]string, len(speciesDefs))
	for i, def := range speciesDefs {
		names[i] = def.name
	}
	return names
}

func speciesSprites() map[string][][]string {
	byName := make(map[string][][]string, len(speciesDefs))
	for _, def := range speciesDefs {
		byName[def.name] = def.frames
	}
	return byName
}

// RenderSprite returns the ASCII art lines for a companion at the given
// animation frame. Frame wraps around the available frames for the species.
func RenderSprite(c *Companion, frame int) []string {
	frames, ok := sprites[c.Species]
	if !ok || len(frames) == 0 {
		return []string{"  (?.?)  ", " unknown "}
	}
	idx := frame % len(frames)
	// Return a copy so callers can't mutate the sprite data.
	result := make([]string, len(frames[idx]))
	copy(result, frames[idx])
	return result
}
