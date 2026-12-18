package project

// EventSheet is the source document for the visual event-sheet compiler.
// It lives at events/<id>.json; the compiler writes the deterministic Lua
// module scripts/events/<id>.lua.
type EventSheet struct {
	Format      int            `json:"format"`
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Scope       string         `json:"scope"` // scene | entity | global
	Description string         `json:"description,omitempty"`
	Variables   map[string]any `json:"variables,omitempty"`
	Blocks      []EventBlock   `json:"blocks"`

	Path string `json:"-"`
}

// EventBlock is one trigger with conditions and actions.
type EventBlock struct {
	ID         string       `json:"id"`
	Name       string       `json:"name"`
	Enabled    *bool        `json:"enabled,omitempty"` // nil means true
	Trigger    EventTrigger `json:"trigger"`
	Logic      string       `json:"logic,omitempty"` // all | any
	Conditions []Condition  `json:"conditions,omitempty"`
	Actions    []Action     `json:"actions,omitempty"`
	// SubEvents run only when this block's trigger and conditions pass.
	// Their own trigger is ignored and inherited from the parent.
	SubEvents []EventBlock `json:"subEvents,omitempty"`
}

// EnabledValue reports whether the block is enabled (default true).
func (b EventBlock) EnabledValue() bool { return b.Enabled == nil || *b.Enabled }

// EventTrigger kinds:
//
//	scene_start, every_frame, key_pressed, key_released,
//	trigger_enter, trigger_exit, signal, collision_enter, collision_exit
type EventTrigger struct {
	Type    string  `json:"type"`
	Key     string  `json:"key,omitempty"`
	Trigger string  `json:"trigger,omitempty"`
	Signal  string  `json:"signal,omitempty"`
	Other   string  `json:"other,omitempty"`
	Seconds float64 `json:"seconds,omitempty"`
	Repeat  bool    `json:"repeat,omitempty"`
}

// Condition types:
//
//	compare_variable, key_down, entity_overlaps, entity_on_ground,
//	distance_less, chance, entity_alive, has_property.
type Condition struct {
	Type     string  `json:"type"`
	Variable string  `json:"variable,omitempty"`
	Op       string  `json:"op,omitempty"` // eq ne lt le gt ge
	Value    Value   `json:"value,omitempty"`
	Entity   string  `json:"entity,omitempty"`
	Other    string  `json:"other,omitempty"`
	Key      string  `json:"key,omitempty"`
	Distance float64 `json:"distance,omitempty"`
	Percent  float64 `json:"percent,omitempty"`
}

// Action types:
//
//	move_entity, set_velocity, play_animation, play_sound, set_variable,
//	change_scene, show_dialogue, spawn_entity, destroy_entity, emit_signal,
//	camera_follow, camera_shake, set_gravity_scale, restart_scene, log
type Action struct {
	Type      string  `json:"type"`
	Entity    string  `json:"entity,omitempty"`
	Variable  string  `json:"variable,omitempty"`
	Op        string  `json:"op,omitempty"` // set add sub mul div
	Value     Value   `json:"value,omitempty"`
	DX        float64 `json:"dx,omitempty"`
	DY        float64 `json:"dy,omitempty"`
	VX        float64 `json:"vx,omitempty"`
	VY        float64 `json:"vy,omitempty"`
	Speed     float64 `json:"speed,omitempty"`
	Path      string  `json:"path,omitempty"`
	Volume    float64 `json:"volume,omitempty"`
	Loop      bool    `json:"loop,omitempty"`
	Stream    bool    `json:"stream,omitempty"` // play_sound: stream instead of fully decoding
	Scene     string  `json:"scene,omitempty"`
	Speaker   string  `json:"speaker,omitempty"`
	Text      string  `json:"text,omitempty"`
	Seconds   float64 `json:"seconds,omitempty"`
	Prefab    string  `json:"prefab,omitempty"`
	X         float64 `json:"x,omitempty"`
	Y         float64 `json:"y,omitempty"`
	Animation string  `json:"animation,omitempty"`
	Signal    string  `json:"signal,omitempty"`
	Intensity float64 `json:"intensity,omitempty"`
	Duration  float64 `json:"duration,omitempty"`
	Scale     float64 `json:"scale,omitempty"`
	Message   string  `json:"message,omitempty"`
}

// Value is a small, no-code expression.
//
// Types: number, string, bool, variable, entity_property, random.
type Value struct {
	Type   string  `json:"type,omitempty"`
	Number float64 `json:"number,omitempty"`
	String string  `json:"string,omitempty"`
	Bool   bool    `json:"bool,omitempty"`
	Name   string  `json:"name,omitempty"`
	Entity string  `json:"entity,omitempty"`
	Min    float64 `json:"min,omitempty"`
	Max    float64 `json:"max,omitempty"`
}

// TriggerKinds lists the supported event triggers in UI order.
var TriggerKinds = []string{
	"scene_start", "every_frame", "key_pressed", "key_released",
	"trigger_enter", "trigger_exit", "signal", "collision_enter", "collision_exit",
}

// ConditionKinds lists the supported conditions in UI order.
var ConditionKinds = []string{
	"compare_variable", "key_down", "entity_overlaps", "entity_on_ground",
	"distance_less", "chance", "entity_alive", "has_property",
}

// ActionKinds lists the supported actions in UI order.
var ActionKinds = []string{
	"move_entity", "set_velocity", "play_animation", "play_sound",
	"set_variable", "change_scene", "show_dialogue", "spawn_entity",
	"destroy_entity", "emit_signal", "camera_follow", "camera_shake",
	"set_gravity_scale", "restart_scene", "log",
}

// Operators for compare_variable and set_variable.
var CompareOps = []string{"eq", "ne", "lt", "le", "gt", "ge"}
var AssignOps = []string{"set", "add", "sub", "mul", "div"}
var ValueTypes = []string{"number", "string", "bool", "variable", "entity_property", "random"}
var Scopes = []string{"entity", "scene", "global"}
