package mpris2client

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/godbus/dbus/v5"
)

const (
	INTERFACE = "org.mpris.MediaPlayer2"
	PATH      = "/org/mpris/MediaPlayer2"
	MATCH_NOC = "type='signal',path='/org/freedesktop/DBus',interface='org.freedesktop.DBus',member='NameOwnerChanged'"
	MATCH_PC  = "type='signal',path='/org/mpris/MediaPlayer2',interface='org.freedesktop.DBus.Properties'"
	Refresh   = "refresh"
)

var knownPlayers = map[string]string{
	"plasma-browser-integration": "Browser",
	"noson":                      "Noson",
}

var knownBrowsers = map[string]string{
	"mozilla":  "Firefox",
	"chrome":   "Chrome",
	"chromium": "Chromium",
}

type Player struct {
	Player              dbus.BusObject
	FullName            string
	Name                string
	Title               string
	Artist              string
	AlbumArtist         string
	Album               string
	TrackNumber, Length int
	Position            int64
	pid                 uint32
	Playing, Stopped    bool
	metadata            map[string]dbus.Variant
	conn                *dbus.Conn
	poll                int
	interpolate         bool
}

func NewPlayer(conn *dbus.Conn, name string, interpolate bool, poll int) (p *Player) {
	playerName := strings.ReplaceAll(name, INTERFACE+".", "")
	var pid uint32
	conn.BusObject().Call("org.freedesktop.DBus.GetConnectionUnixProcessID", 0, name).Store(&pid)
	for key, val := range knownPlayers {
		if strings.Contains(name, key) {
			playerName = val
			break
		}
	}
	if playerName == "Browser" {
		file, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
		if err == nil {
			cmd := string(file)
			for key, val := range knownBrowsers {
				if strings.Contains(cmd, key) {
					playerName = val
					break
				}
			}
		}
	}
	p = &Player{
		Player:      conn.Object(name, PATH),
		conn:        conn,
		Name:        playerName,
		FullName:    name,
		pid:         pid,
		interpolate: interpolate,
		poll:        poll,
	}
	p.Refresh()
	return
}

func (p *Player) Exists() bool {
	pid := uint32(0)
	p.conn.BusObject().Call("org.freedesktop.DBus.GetConnectionUnixProcessID", 0, p.FullName).Store(&pid)
	return pid != 0
}

func (p *Player) String() string {
	return fmt.Sprintf("Name: %s; Playing: %t; PID: %d", p.FullName, p.Playing, p.pid)
}

func (p *Player) Refresh() (err error) {
	var properties map[string]dbus.Variant
	err = p.Player.Call("org.freedesktop.DBus.Properties.GetAll", 0, INTERFACE+".Player").Store(&properties)
	if err != nil {
		p.Playing = false
		p.Stopped = false
		p.metadata = map[string]dbus.Variant{}
		p.Title = ""
		p.Artist = ""
		p.AlbumArtist = ""
		p.Album = ""
		p.TrackNumber = -1
		p.Length = 0
		return
	}

	p.updateFromProperties(properties)
	return nil
}

func (p *Player) updateFromProperties(properties map[string]dbus.Variant) {
	if val, ok := properties["PlaybackStatus"]; ok {
		strVal := val.Value().(string)
		if strings.Contains(strVal, "Playing") {
			p.Playing = true
			p.Stopped = false
		} else if strings.Contains(strVal, "Paused") {
			p.Playing = false
			p.Stopped = false
		} else {
			p.Playing = false
			p.Stopped = true
		}
	}

	if metadata, ok := properties["Metadata"]; ok {
		p.metadata = metadata.Value().(map[string]dbus.Variant)
		p.updateMetadata()
	}
}

func (p *Player) updateMetadata() {
	switch artist := p.metadata["xesam:artist"].Value().(type) {
	case []string:
		p.Artist = strings.Join(artist, ", ")
	case string:
		p.Artist = artist
	default:
		p.Artist = ""
	}
	switch albumArtist := p.metadata["xesam:albumArtist"].Value().(type) {
	case []string:
		p.AlbumArtist = strings.Join(albumArtist, ", ")
	case string:
		p.AlbumArtist = albumArtist
	default:
		p.AlbumArtist = ""
	}
	switch title := p.metadata["xesam:title"].Value().(type) {
	case string:
		p.Title = title
	default:
		p.Title = ""
	}
	switch album := p.metadata["xesam:album"].Value().(type) {
	case string:
		p.Album = album
	default:
		p.Album = ""
	}
	switch trackNumber := p.metadata["xesam:trackNumber"].Value().(type) {
	case int32:
		p.TrackNumber = int(trackNumber)
	default:
		p.TrackNumber = -1
	}
	switch length := p.metadata["mpris:length"].Value().(type) {
	case int64:
		p.Length = int(length) / 1000000
	case uint64:
		p.Length = int(length) / 1000000
	default:
		p.Length = 0
	}
}

func µsToString(µs int64) string {
	seconds := int(µs / 1000000)
	minutes := int(seconds / 60)
	seconds -= minutes * 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

func (p *Player) GetPosition() bool {
	pos, err := p.Player.GetProperty(INTERFACE + ".Player.Position")
	if err != nil {
		return false
	}
	switch position := pos.Value().(type) {
	case int64:
		p.Position = position
	case uint64:
		p.Position = int64(position)
	default:
		p.Position = 0
		return false
	}
	return true
}

func (p *Player) getPosition() (int64, bool) {
	pos, err := p.Player.GetProperty(INTERFACE + ".Player.Position")
	if err != nil {
		return 0, false
	}
	switch position := pos.Value().(type) {
	case int64:
		return position, true
	case uint64:
		return int64(position), true
	default:
		return 0, false
	}
}

func (p *Player) StringPosition() string {
	v := p.metadata["mpris:length"].Value()
	var l int64
	switch val := v.(type) {
	case int64:
		l = val
	case uint64:
		l = int64(val)
	default:
		return ""
	}
	if l == 0 {
		return ""
	}
	length := µsToString(l)
	if length == "" {
		return ""
	}
	pos, ok := p.getPosition()
	if !ok {
		return ""
	}
	if pos == 0 {
		return ""
	}
	position := µsToString(pos)
	if position == "" {
		return ""
	}
	if p.interpolate && position == µsToString(p.Position) {
		np := p.Position + int64(p.poll*1000000)
		position = µsToString(np)
	}
	p.Position = pos
	return position + "/" + length
}

func (p *Player) Next() { p.Player.Call(INTERFACE+".Player.Next", 0) }

func (p *Player) Previous() { p.Player.Call(INTERFACE+".Player.Previous", 0) }

func (p *Player) Toggle() { p.Player.Call(INTERFACE+".Player.PlayPause", 0) }

type Message struct {
	Name, Value string
}

type PlayerArray []*Player

func (ls PlayerArray) Len() int {
	return len(ls)
}

func (ls PlayerArray) Less(i, j int) bool {
	var states [2]uint8
	for i, p := range []bool{ls[i].Playing, ls[j].Playing} {
		if p {
			states[i] = 1
		}
	}
	return states[0] > states[1]
}

func (ls PlayerArray) Swap(i, j int) {
	ls[i], ls[j] = ls[j], ls[i]
}

type Mpris2 struct {
	List          PlayerArray
	Current       uint
	conn          *dbus.Conn
	Messages      chan Message
	interpolate   bool
	poll          int
	autofocus     bool
	playerctldUID string
}

func NewMpris2(conn *dbus.Conn, interpolate bool, poll int, autofocus bool) *Mpris2 {
	return &Mpris2{
		List:        PlayerArray{},
		Current:     0,
		conn:        conn,
		Messages:    make(chan Message),
		interpolate: interpolate,
		poll:        poll,
	}
}

func (pl *Mpris2) Listen() {
	c := make(chan *dbus.Signal, 10)
	pl.conn.BusObject().Call("org.freedesktop.DBus.AddMatch", 0, MATCH_NOC)
	pl.conn.BusObject().Call("org.freedesktop.DBus.AddMatch", 0, MATCH_PC)
	pl.conn.Signal(c)
	for v := range c {
		if strings.Contains(v.Name, "NameOwnerChanged") {
			switch name := v.Body[0].(type) {
			case string:
				var pid uint32
				pl.conn.BusObject().Call("org.freedesktop.DBus.GetConnectionUnixProcessID", 0, name).Store(&pid)
				if strings.Contains(name, "playerctld") {
					pl.playerctldUID = v.Sender
				} else if strings.Contains(name, INTERFACE) {
					if pid == 0 {
						pl.Remove(name)
						pl.Messages <- Message{Name: "remove", Value: name}
					} else {
						pl.New(name)
						pl.Messages <- Message{Name: "add", Value: name}
					}
				}
			}
		} else if strings.Contains(v.Name, "PropertiesChanged") && strings.Contains(v.Body[0].(string), INTERFACE+".Player") && v.Sender != pl.playerctldUID {
			if p := pl.findPlayer(v.Sender); p != nil {
				p.Refresh()
				pl.Messages <- Message{Name: "refresh", Value: ""}
			} else {
				pl.Refresh()
			}
		}
	}
}

func (pl *Mpris2) findPlayer(sender string) *Player {
	for _, p := range pl.List {
		if p.FullName == sender {
			return p
		}
	}
	return nil
}

func (pl *Mpris2) Remove(fullName string) {
	currentName := pl.List[pl.Current].FullName
	var i int
	found := false
	for ind, p := range pl.List {
		if p.FullName == fullName {
			i = ind
			found = true
			break
		}
	}
	if !found {
		return
	}
	pl.List[0], pl.List[i] = pl.List[i], pl.List[0]
	pl.List = pl.List[1:]
	found = false
	for ind, p := range pl.List {
		if p.FullName == currentName {
			pl.Current = uint(ind)
			found = true
			break
		}
	}
	if !found {
		pl.Current = 0
		pl.Refresh()
	}
}

func (pl *Mpris2) Reload() error {
	var buses []string
	err := pl.conn.BusObject().Call("org.freedesktop.DBus.ListNames", 0).Store(&buses)
	if err != nil {
		return err
	}
	for _, name := range buses {
		if strings.Contains(name, "playerctld") {
			uid := ""
			pl.conn.BusObject().Call("org.freedesktop.DBus.GetNameOwner", 0, name).Store(&uid)
			pl.playerctldUID = uid
		} else if strings.HasPrefix(name, INTERFACE) {
			pl.New(name)
		}
	}
	return nil
}

func (pl *Mpris2) String() string {
	resp := ""
	pad := 0
	i := len(pl.List)
	for i != 0 {
		i /= 10
		pad++
	}
	for i, p := range pl.List {
		symbol := ""
		if uint(i) == pl.Current {
			symbol = "*"
		}
		resp += fmt.Sprintf("%0"+strconv.Itoa(pad)+"d", i) + symbol + ": " + p.String() + "\n"
	}
	return resp
}

func (pl *Mpris2) New(name string) {
	pl.List = append(pl.List, NewPlayer(pl.conn, name, pl.interpolate, pl.poll))
	if pl.autofocus {
		pl.Current = uint(len(pl.List) - 1)
	}
}

func (pl *Mpris2) Sort() {
	sort.Sort(pl.List)
	pl.Current = 0
}

func (pl *Mpris2) Refresh() {
	for i := range pl.List {
		pl.List[i].Refresh()
	}
	pl.Messages <- Message{Name: "refresh", Value: ""}
}
