package output

import (
	"errors"
	"reflect"
	"testing"
)

func TestParsePulse(t *testing.T) {
	in := "0\talsa_output.pci-0000_00_1f.3.analog-stereo\tPipeWire\ts32le 2ch 48000Hz\tSUSPENDED\n" +
		"57\tbluez_output.AA_BB.1\tPipeWire\ts16le 2ch 44100Hz\tRUNNING\n\n"
	want := []string{"alsa_output.pci-0000_00_1f.3.analog-stereo", "bluez_output.AA_BB.1"}
	if got := ParsePulse([]byte(in)); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestParseALSA(t *testing.T) {
	in := "null\n    Discard all samples (playback) or generate zero samples (capture)\n" +
		"default\n    Default Audio Device\nsysdefault:CARD=PCH\n    HDA Intel PCH, ALC\n" +
		"hw:CARD=PCH,DEV=0\n    HDA Intel PCH, ALC\n"
	want := []string{"default", "sysdefault:CARD=PCH", "hw:CARD=PCH,DEV=0"}
	if got := ParseALSA([]byte(in)); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestListPicksCommand(t *testing.T) {
	var cmd string
	run := func(name string, args ...string) ([]byte, error) { cmd = name; return nil, nil }
	List(run, "pulseaudio")
	if cmd != "pactl" {
		t.Fatal(cmd)
	}
	List(run, "alsa")
	if cmd != "aplay" {
		t.Fatal(cmd)
	}
	if _, err := List(func(string, ...string) ([]byte, error) { return nil, errors.New("x") }, "alsa"); err == nil {
		t.Fatal("want error")
	}
}
