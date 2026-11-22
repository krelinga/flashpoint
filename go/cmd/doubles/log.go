package main

import (
	"fmt"
	"strings"
)

type Logger interface {
	Log(Event)
	Push()
	Pop()
}

type Event interface {
	Summary() string
}

type NullLogger struct{}

func (_ NullLogger) Log(Event) {}

func (_ NullLogger) Push() {}

func (_ NullLogger) Pop() {}

type ConsoleLogger struct {
	depth int
}

func (l *ConsoleLogger) Log(e Event) {
	if l.depth < 0 {
		panic("Pop() called without corresponding Push()")
	}
	prefix := strings.Repeat("  ", l.depth)
	fmt.Println(prefix + e.Summary())
}

func (l *ConsoleLogger) Push() {
	l.depth++
}

func (l *ConsoleLogger) Pop() {
	l.depth--
	
}

type EventRecord struct {
	Event    Event
	Children *EventRecords
}

type EventRecords []*EventRecord

type RecordingLogger struct {
	EventRecords *EventRecords
	depth int
}

func (rl *RecordingLogger) Log(event Event) {
	if rl.EventRecords == nil {
		return
	}
	if rl.depth < 0 {
		panic("Pop() called without corresponding Push()")
	}
	if rl.EventRecords == nil {
		rl.EventRecords = new(EventRecords)
	}
	tip := rl.EventRecords
	for range rl.depth {
		last := (*tip)[len(*tip) - 1]
		if last.Children == nil {
			last.Children = new(EventRecords)
		}
		tip = last.Children
	}
	*tip = append(*tip, &EventRecord{
		Event: event,
	})
}

func (rl *RecordingLogger) Push() {
	rl.depth++
}

func (rl *RecordingLogger) Pop() {
	rl.depth--
}

func (rl *RecordingLogger) Balanced() bool {
	return rl.depth == 0
}

type InitiativeEvent struct {
	Winner *Ship
}

func (e InitiativeEvent) Summary() string {
	return fmt.Sprintf("%s wins initiative", e.Winner.Name)
}

type AttackEvent struct {
	Attacker   *Ship
	Target     *Ship
	Range      int
	Volley     Volley
	Roll       int
	AnyRerolls bool
	Damage     Damage
}

func (e AttackEvent) Summary() string {
	sb := &strings.Builder{}
	fmt.Fprintf(sb, "%s attacks %s", e.Attacker.Name, e.Target.Name)
	multiWeaponVolley := len(e.Volley.WeaponIdxs) > 1
	modifiers := e.Volley.UseAI || e.AnyRerolls || multiWeaponVolley
	if modifiers {
		sb.WriteString(" (")
		var needSep bool
		writeModifier := func(modifier string) {
			if needSep {
				sb.WriteString(", ")
			}
			sb.WriteString(modifier)
			needSep = true
		}
		if e.Volley.UseAI {
			writeModifier("with AI")
		}
		if e.AnyRerolls {
			writeModifier("with rerolls")
		}
		if multiWeaponVolley {
			writeModifier(fmt.Sprintf("with volley of %d weapons", len(e.Volley.WeaponIdxs)))
		}
		sb.WriteString(")")
	}
	weapon := e.Volley.getWeapon(e.Attacker)
	fmt.Fprintf(sb, " at range %d with %s and", e.Range, weapon.Name)
	hit := e.Roll >= e.Target.Aspect
	if hit {
		fmt.Fprint(sb, " hits")
	} else {
		fmt.Fprint(sb, " misses")
	}
	fmt.Fprintf(sb, " (roll: %d vs aspect: %d)", e.Roll, e.Target.Aspect)
	if hit {
		fmt.Fprintf(sb, " and deals damage: %s", e.Damage)
	}
	return sb.String()
}

type NewRoundEvent struct {
	Round int
}

func (e NewRoundEvent) Summary() string {
	return fmt.Sprintf("Round %d begins", e.Round)
}

type WeaponAttackTurnEvent struct {
	Ship *Ship
}

func (e WeaponAttackTurnEvent) Summary() string {
	return fmt.Sprintf("%s's weapon attack turn begins", e.Ship.Name)
}

type PDCTurnEvent struct {
	Target     *Ship
	BaseThreat int
	PdcHits    int
	Damage     Damage
}

func (e PDCTurnEvent) AdjustedThreat() int {
	return max(e.BaseThreat-e.PdcHits, 0)
}

func (e PDCTurnEvent) Summary() string {
	sb := &strings.Builder{}
	fmt.Fprintf(sb, "%s conducts PDC: %d threat ", e.Target.Name, e.BaseThreat)
	adjustedThreat := e.AdjustedThreat()
	if adjustedThreat == e.BaseThreat {
		fmt.Fprint(sb, "(PDC ineffective)")
	} else {
		fmt.Fprintf(sb, "(reduced to %d by %d PDC hits)", adjustedThreat, e.PdcHits)
	}
	if e.AdjustedThreat() > 0 {
		fmt.Fprintf(sb, ", damage was %s", e.Damage)
	}
	return sb.String()
}

type SalvoLaunchEvent struct {
	Attacker, Target *Ship
	NumSalvos        int
	SalvoThreat      int
}

func (e SalvoLaunchEvent) Summary() string {
	return fmt.Sprintf("%s launches %d salvos of threat %d at %s", e.Attacker.Name, e.NumSalvos, e.SalvoThreat, e.Target.Name)
}
