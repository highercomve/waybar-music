package player

import (
	"fmt"
	"strconv"
	"strings"
	"sync"

	mpris2 "github.com/highercomve/waybar-music/pkg/mpris2client"
)

// Player struct holds player data
type Player struct {
	*mpris2.Player
	Duplicate bool
}

// FromData populates a player from a data string.
// length-µS
// position-µS
// playing (0 or 1)
// artist
// album
// title
// player
func FromData(p *Player, cmd string) {
	p.Duplicate = true
	values := make([]string, 7)
	prev := 0
	current := 0
	for i := range cmd {
		if current == len(values) {
			break
		}
		if cmd[i] == '\n' {
			values[current] = cmd[prev:i]
			prev = i + 1
			current++
		}
	}
	l, err := strconv.ParseInt(values[0], 10, 64)
	if err != nil {
		l = -1
	}
	p.Length = int(l) / 1000000
	pos, err := strconv.ParseInt(values[1], 10, 64)
	if err != nil {
		pos = -1
	}
	p.Position = pos

	p.Playing = values[2] == "1"
	p.Artist = values[3]
	p.Album = values[4]
	p.Title = values[5]
	p.Name = values[6]
}

// ToData converts player data to a string.
func ToData(p *Player) string {
	var sb strings.Builder
	sb.WriteString(strconv.FormatInt(int64(p.Length*1000000), 10))
	sb.WriteRune('\n')
	sb.WriteString(strconv.FormatInt(p.Position, 10))
	sb.WriteRune('\n')
	if p.Playing {
		sb.WriteString("1")
	} else {
		sb.WriteString("0")
	}
	sb.WriteRune('\n')
	sb.WriteString(p.Artist)
	sb.WriteRune('\n')
	sb.WriteString(p.Album)
	sb.WriteRune('\n')
	sb.WriteString(p.Title)
	sb.WriteRune('\n')
	sb.WriteString(p.Name)
	sb.WriteRune('\n')
	return sb.String()
}

func secondsToString(seconds int) string {
	minutes := seconds / 60
	seconds -= minutes * 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

var (
	scrollStates = make(map[string]*Scroller)
	scrollMutex  = &sync.Mutex{}
)

// Scroller handles text scrolling
type Scroller struct {
	text       string
	index      int
	width      int
	paddedText string
	separator  string
}

func (s *Scroller) next() string {
	runes := []rune(s.text)
	if len(runes) <= s.width {
		s.index = 0
		return s.text
	}
	if s.paddedText == "" {
		s.separator = " - "
		s.paddedText = s.text + s.separator + s.text
	}
	paddedRunes := []rune(s.paddedText)
	if s.index+s.width > len(paddedRunes) {
		s.index = 0
	}
	res := string(paddedRunes[s.index : s.index+s.width])
	s.index++
	if s.index > len(runes)+len([]rune(s.separator)) {
		s.index = 0
	}
	return res
}

// JSONOptions holds options for generating the JSON output for Waybar.
type JSONOptions struct {
	Play        string
	Pause       string
	Sep         string
	Order       string
	ShowPos     bool
	ScrollWidth int
}

// JSON returns json for waybar to consume.
func JSON(p *Player, opts *JSONOptions) string {
	var sb strings.Builder
	artist := strings.ReplaceAll(p.Artist, `"`, `\"`)
	album := strings.ReplaceAll(p.Album, `"`, `\"`)
	title := strings.ReplaceAll(p.Title, `"`, `\"`)
	name := strings.ReplaceAll(p.Name, `"`, `\"`)
	symbol := opts.Play
	sb.WriteString(`{"class":"`)
	if p.Playing {
		symbol = opts.Pause
		sb.WriteString("playing")
	} else {
		sb.WriteString("paused")
	}
	var pos string
	if opts.ShowPos {
		if !p.Duplicate {
			pos = p.StringPosition()
			if pos != "" {
				pos = "(" + pos + ")"
			}
		} else {
			pos = "(" + secondsToString(int(p.Position/1000000)) + "/" + secondsToString(p.Length) + ")"
		}
	}
	var text string
	text = symbol
	if title != "" {
		text += " " + title
	}
	if pos != "" && opts.ShowPos {
		text += " " + pos
	}

	if opts.ScrollWidth > 0 && len(text) > opts.ScrollWidth {
		scrollMutex.Lock()
		scroller, ok := scrollStates[p.Name]
		if !ok || scroller.text != text {
			scrollStates[p.Name] = &Scroller{
				text:  text,
				width: opts.ScrollWidth,
			}
			scroller = scrollStates[p.Name]
		}
		text = scroller.next()
		scrollMutex.Unlock()
	}

	sb.WriteString(`","text":"`)
	sb.WriteString(text)
	sb.WriteString(`","tooltip":"`)
	sb.WriteString(strings.ReplaceAll(title, "&", "&amp;"))
	sb.WriteString(`\n`)
	if artist != "" {
		sb.WriteString("by ")
		sb.WriteString(strings.ReplaceAll(artist, "&", "&amp;"))
		sb.WriteString(`\n`)
	}
	if album != "" {
		sb.WriteString("from ")
		sb.WriteString(strings.ReplaceAll(album, "&", "&amp;"))
		sb.WriteString(`\n`)
	}
	sb.WriteString("(")
	sb.WriteString(name)
	sb.WriteString(`)"}`)
	return sb.String()
}
