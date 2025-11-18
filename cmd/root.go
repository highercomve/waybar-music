package cmd

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
	mpris2 "github.com/highercomve/waybar-music/pkg/mpris2client"
	"github.com/highercomve/waybar-music/pkg/player"
)

// Various paths and values to use elsewhere.
const (
	SOCK    = "/tmp/waybar-music.sock"
	LOGFILE = "/tmp/waybar-music.log"
	POLL    = 1
)

// Mostly default values for flag options.
var (
	PLAY         = "▶"
	PAUSE        = "⏸"
	SEP          = " - "
	ORDER        = "SYMBOL:ARTIST:ALBUM:TITLE:POSITION"
	AUTOFOCUS    = false
	COMMANDS     = []string{"player-next", "player-prev", "next", "prev", "toggle", "play", "pause", "list"}
	SHOW_POS     = false
	INTERPOLATE  = false
	REPLACE      = false
	SCROLL_WIDTH = 0
	USE_POLLING  = false
	WRITER       = io.Writer(os.Stdout)
)

const (
	cPlayerNext     = "pn"
	cPlayerPrev     = "pp"
	cNext           = "mn"
	cPrev           = "mp"
	cToggle         = "mt"
	cList           = "ls"
	cShare          = "sh"
	cPreShare       = "ps"
	cDataShare      = "ds"
	rSuccess        = "sc"
	rInvalidCommand = "iv"
	rFailed         = "fa"
)

func stringToCmd(str string) string {
	switch str {
	case "player-next":
		return cPlayerNext
	case "player-prev":
		return cPlayerPrev
	case "next":
		return cNext
	case "prev":
		return cPrev
	case "toggle", "play", "pause":
		return cToggle
	case "list":
		return cList
	case "share":
		return cShare
	case "data-share":
		return cDataShare
	case "pre-share":
		return cPreShare
	}
	return ""
}

func execCommand(cmd string) {
	conn, err := net.Dial("unix", SOCK)
	if err != nil {
		log.Fatalln("Couldn't dial:", err)
	}
	shortCmd := stringToCmd(cmd)
	_, err = conn.Write([]byte(shortCmd))
	if err != nil {
		log.Fatalln("Couldn't send command")
	}
	if cmd == "list" {
		buf := make([]byte, 512)
		nr, err := conn.Read(buf)
		if err != nil {
			log.Fatalln("Couldn't read response.")
		}
		response := string(buf[0:nr])
		fmt.Println("Response:")
		fmt.Printf("%s", response)
	}
	os.Exit(0)
}

func duplicateOutput(jsonOpts *player.JSONOptions) error {
	os.Stderr.WriteString("waybar-music is already running. This instance will clone its output.")

	conn, err := net.Dial("unix", SOCK)
	if err != nil {
		return err
	}
	defer conn.Close()

	_, err = conn.Write([]byte(cShare))
	if err != nil {
		return err
	}

	buf := make([]byte, 1024)
	for {
		nr, err := conn.Read(buf)
		if err != nil {
			return err
		}
		fmt.Print(string(buf[0:nr]))
	}
}

func handlePlayerNext(players *player.Manager) {
	length := len(players.Mpris2.List)
	if length > 1 {
		if players.Mpris2.Current < uint(length-1) {
			players.Mpris2.Current++
		} else {
			players.Mpris2.Current = 0
		}
		players.Mpris2.Refresh()
	}
}

func handlePlayerPrev(players *player.Manager) {
	length := len(players.Mpris2.List)
	if length > 1 {
		if players.Mpris2.Current != 0 {
			players.Mpris2.Current--
		} else {
			players.Mpris2.Current = uint(length - 1)
		}
		players.Mpris2.Refresh()
	}
}

func handleNext(players *player.Manager) {
	players.Next()
}

func handlePrev(players *player.Manager) {
	players.Prev()
}

func handleToggle(players *player.Manager) {
	players.Toggle()
}

func handleList(players *player.Manager, con net.Conn) {
	con.Write([]byte(players.Mpris2.String()))
}

func listenForCommands(players *player.Manager, listener net.Listener) {
	for {
		con, err := listener.Accept()
		if err != nil {
			// The listener was closed, so we can exit this goroutine.
			return
		}
		go handleConnection(con, players)
	}
}

func handleConnection(con net.Conn, players *player.Manager) {
	defer con.Close()
	buf := make([]byte, 2)
	nr, err := con.Read(buf)
	if err != nil {
		log.Println("Couldn't read:", err)
		return
	}
	command := string(buf[0:nr])
	switch command {
	case cPlayerNext:
		handlePlayerNext(players)
	case cPlayerPrev:
		handlePlayerPrev(players)
	case cNext:
		handleNext(players)
	case cPrev:
		handlePrev(players)
	case cToggle:
		handleToggle(players)
	case cList:
		handleList(players, con)
	case cShare:
		WRITER = io.MultiWriter(os.Stdout, con)
	default:
		fmt.Println("Invalid command")
	}
}

func connectToDBusWithRetry() *dbus.Conn {
	var conn *dbus.Conn
	var err error
	timeout := time.After(30 * time.Second)
	tick := time.NewTicker(1 * time.Second)
	defer tick.Stop()

	for {
		select {
		case <-timeout:
			log.Fatalln("Error connecting to DBus after 30 seconds:", err)
		case <-tick.C:
			log.Println("Connecting to D-Bus...")
			conn, err = dbus.SessionBus()
			if err == nil {
				log.Println("D-Bus connection successful.")
				return conn
			}
			log.Println("Failed to connect to D-Bus, retrying...", err)
		}
	}
}

func Start() {
	logfile, err := os.OpenFile(LOGFILE, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0666)
	if err != nil {
		log.Fatalf("Couldn't open %s for writing: %s", LOGFILE, err)
	}
	log.SetOutput(logfile)
	var command string

	flag.StringVar(&PLAY, "play", PLAY, "Play symbol/text to use.")
	flag.StringVar(&PAUSE, "pause", PAUSE, "Pause symbol/text to use.")
	flag.StringVar(&SEP, "separator", SEP, "Separator string to use between artist, album, and title.")
	flag.StringVar(&ORDER, "order", ORDER, "Element order. An extra \"PLAYER\" element is also available.")
	flag.BoolVar(&AUTOFOCUS, "autofocus", AUTOFOCUS, "Auto switch to currently playing music players.")
	flag.BoolVar(&SHOW_POS, "position", SHOW_POS, "Show current position between brackets, e.g (04:50/05:00)")
	flag.BoolVar(&INTERPOLATE, "interpolate", INTERPOLATE, "Interpolate track position (helpful for players that don't update regularly, e.g mpDris2)")
	flag.BoolVar(&REPLACE, "replace", REPLACE, "replace existing waybar-music if found. When false, new instance will clone the original instances output.")
	flag.StringVar(&command, "send", "", "send command to already runnning waybar-music instance. (options: "+strings.Join(COMMANDS, "/")+")")
	flag.IntVar(&SCROLL_WIDTH, "scroll-width", SCROLL_WIDTH, "Max width for scrolling text. 0 to disable.")
	flag.BoolVar(&USE_POLLING, "use-polling", USE_POLLING, "Use polling instead of listening to DBus signals")
	flag.Parse()
	os.Stderr = logfile

	jsonOpts := &player.JSONOptions{
		Play:        PLAY,
		Pause:       PAUSE,
		Sep:         SEP,
		Order:       ORDER,
		ShowPos:     SHOW_POS,
		ScrollWidth: SCROLL_WIDTH,
	}

	if command != "" {
		execCommand(command)
	}

	log.Println("Starting waybar-music...")
	log.Println("Checking for existing socket...")
	if _, err := os.Stat(SOCK); err == nil {
		log.Println("Socket found.")
		if REPLACE {
			log.Println("Replace flag is set, removing existing socket.")
			os.Remove(SOCK)
		} else {
			log.Println("Attempting to duplicate output...")
			if err := duplicateOutput(jsonOpts); err != nil {
				os.Stderr.WriteString("Couldn't connect to socket, deleting instead: " + err.Error())
				os.Remove(SOCK)
			}
			return
		}
	}
	log.Println("Socket check complete.")

	log.Println("Establishing socket listener...")
	listener, err := net.Listen("unix", SOCK)
	if err != nil {
		log.Fatalf("Couldn't establish socket connection at %s (error %s)\n", SOCK, err)
	}
	log.Println("Socket listener established.")

	conn := connectToDBusWithRetry()

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	go func() {
		<-c
		listener.Close()
		os.Remove(SOCK)
		conn.Close()
		os.Exit(0)
	}()
	players := player.NewManager(
		mpris2.NewMpris2(conn, INTERPOLATE, POLL, AUTOFOCUS),
	)
	players.Mpris2.Reload()
	lastLine := ""
	renderCh := make(chan bool, 1)
	go listenForCommands(players, listener)
	if USE_POLLING {
		go func() {
			for {
				time.Sleep(time.Duration(POLL) * time.Second)
				players.Mpris2.Reload()
				renderCh <- true
			}
		}()
	} else {
		go players.Mpris2.Listen()
	}
	if SHOW_POS || SCROLL_WIDTH > 0 {
		go func() {
			for {
				if SCROLL_WIDTH > 0 {
					time.Sleep(300 * time.Millisecond)
				} else {
					time.Sleep(5 * time.Second)
				}
				if len(players.Mpris2.List) != 0 {
					if players.Mpris2.List[players.Mpris2.Current].Playing {
						renderCh <- true
					}
				}
			}
		}()
	}

	renderCh <- true
	for {
		select {
		case v := <-players.Mpris2.Messages:
			if v.Name == "refresh" {
				if AUTOFOCUS {
					players.Mpris2.Sort()
				}
				renderCh <- true
			}
		case <-renderCh:
			if l := players.JSON(jsonOpts); l != lastLine {
				lastLine = l
				fmt.Fprintln(WRITER, l)
			}
		}
	}
}
