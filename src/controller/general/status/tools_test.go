package status

import (
	"encoding/json"
	"testing"

	"github.com/faradey/madock/v4/src/helper/statustools"
)

// A registered tool's state goes into --json beside cron's, as flat fields, and
// cron's own fields are untouched by it.
func TestARegisteredToolIsInTheJSON(t *testing.T) {
	tools := ToolsStatus{
		CronEnabled: true,
		CronRunning: false,
		CronJobs:    -1,
		Extra: []extraTool{{key: "supervisor", label: "Supervisor",
			state: statustools.State{Enabled: true, Running: false}}},
	}
	data, err := json.Marshal(StatusOutput{Tools: tools})
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Tools map[string]any `json:"tools"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("%v\n%s", err, data)
	}
	for key, want := range map[string]any{
		"supervisor_enabled": true,
		"supervisor_running": false,
		"cron_enabled":       true,
		"cron_running":       false,
		"cron_jobs":          float64(-1),
	} {
		if got.Tools[key] != want {
			t.Errorf("tools.%s = %v, want %v\n%s", key, got.Tools[key], want, data)
		}
	}
}

// Without a registered tool the JSON is what it always was.
func TestWithoutToolsTheJSONIsUnchanged(t *testing.T) {
	data, err := json.Marshal(ToolsStatus{CronEnabled: true})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"cron_enabled":true,"cron_running":false,"cron_jobs":0,"cron_jobs_known":false,"debugger_enabled":false}`
	if string(data) != want {
		t.Errorf("got %s\nwant %s", data, want)
	}
}

func TestStatusAsksEveryRegisteredTool(t *testing.T) {
	statustools.Register(statustools.Tool{Key: "probe", Label: "Probe",
		Check: func(project string, conf map[string]string) statustools.State {
			return statustools.State{Enabled: conf["probe/enabled"] == "true", Running: project == "up"}
		}})
	got := extraTools("down", map[string]string{"probe/enabled": "true"})
	var found bool
	for _, e := range got {
		if e.key == "probe" {
			found = true
			if !e.state.Enabled || e.state.Running {
				t.Errorf("probe state %+v", e.state)
			}
		}
	}
	if !found {
		t.Error("a registered tool was not asked")
	}
}
