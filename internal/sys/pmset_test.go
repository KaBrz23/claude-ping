package sys

import "testing"

const pmsetHead = `2026-12-04 10:00:00 -0300
Assertion status system-wide:
   BackgroundTask                 0
   ApplePushServiceTask           0
   UserIsActive                   1
   PreventUserIdleDisplaySleep    1
   PreventSystemSleep             0
   ExternalMedia                  0
   PreventUserIdleSystemSleep     1
   NoIdleSleepAssertion           0
`

func TestPresentationFromPmset(t *testing.T) {
	cases := []struct {
		name, body string
		want       bool
	}{
		{"nada", pmsetHead + "Listed by owning process:\n   pid 100(powerd): [0x0000000100010001] 00:10:00 PreventUserIdleSystemSleep named: \"Powerd - Prevent sleep while display is on\"\n", false},
		{"resumo sem processo nao conta", pmsetHead + "No assertions.\n", false},
		{"caffeinate -d (macOS 13)", pmsetHead + "Listed by owning process:\n   pid 345(caffeinate): [0x000000010002a001] 00:00:05 NoDisplaySleepAssertion named: \"caffeinate command-line tool\"\n\tTimeout will fire in 25 secs Action=TimeoutActionRelease\n", true},
		{"caffeinate -d (macOS 15)", pmsetHead + "Listed by owning process:\n   pid 345(caffeinate): [0x000000010002a001] 00:00:05 PreventUserIdleDisplaySleep named: \"caffeinate command-line tool\"\n", true},
		{"caffeinate -i nao conta", pmsetHead + "Listed by owning process:\n   pid 345(caffeinate): [0x000000010002a001] 00:00:05 PreventUserIdleSystemSleep named: \"caffeinate command-line tool\"\n", false},
		{"keynote", pmsetHead + "Listed by owning process:\n   pid 812(Keynote): [0x00000001000b0001] 00:02:11 PreventUserIdleDisplaySleep named: \"Keynote is playing a slideshow\"\n", true},
		{"powerpoint", pmsetHead + "Listed by owning process:\n   pid 900(Microsoft PowerPoint): [0x00000001000c0001] 00:00:30 NoDisplaySleepAssertion named: \"Microsoft PowerPoint\"\n", true},
		{"zoom", pmsetHead + "Listed by owning process:\n   pid 77(zoom.us): [0x00000001000d0001] 00:20:00 PreventUserIdleDisplaySleep named: \"Zoom Meeting\"\n", true},
		{"teams com parenteses", pmsetHead + "Listed by owning process:\n   pid 78(Microsoft Teams (work or school)): [0x00000001000e0001] 00:20:00 PreventUserIdleDisplaySleep named: \"Teams call\"\n", true},
		{"chrome video", pmsetHead + "Listed by owning process:\n   pid 55(Google Chrome): [0x00000001000f0001] 00:01:00 PreventUserIdleDisplaySleep named: \"Playing video\"\n", true},
		{"chrome sem video", pmsetHead + "Listed by owning process:\n   pid 55(Google Chrome): [0x00000001000f0001] 00:01:00 PreventUserIdleDisplaySleep named: \"Google Chrome\"\n", false},
		{"app desconhecido ignorado", pmsetHead + "Listed by owning process:\n   pid 66(Amphetamine): [0x0000000100100001] 01:00:00 PreventUserIdleDisplaySleep named: \"Amphetamine\"\n", false},
		{"app conhecido so com assertion de sistema", pmsetHead + "Listed by owning process:\n   pid 123(Keynote): [0x1] 00:02:11 PreventUserIdleSystemSleep named: \"x\"\n", false},
		{"crlf", pmsetHead + "Listed by owning process:\r\n   pid 345(caffeinate): [0x000000010002a001] 00:00:05 NoDisplaySleepAssertion named: \"x\"\r\n", true},
		{"vazio", "", false},
	}
	for _, c := range cases {
		if got := presentationFromPmset(c.body); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
