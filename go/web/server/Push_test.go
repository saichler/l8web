// © 2025 Sharon Aicler (saichler@gmail.com)
//
// Layer 8 Ecosystem is licensed under the Apache License, Version 2.0.
// You may obtain a copy of the License at:
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/saichler/l8reflect/go/reflect/introspecting"
	"github.com/saichler/l8srlz/go/serialize/object"
	"github.com/saichler/l8types/go/ifs"
	"github.com/saichler/l8types/go/testtypes"
	"github.com/saichler/l8types/go/types/l8notify"
	"github.com/saichler/l8utils/go/utils/registry"
)

type pushResources struct {
	ifs.IResources
	registry     ifs.IRegistry
	introspector ifs.IIntrospector
}

func (this *pushResources) Registry() ifs.IRegistry         { return this.registry }
func (this *pushResources) Introspector() ifs.IIntrospector { return this.introspector }

type pushVnic struct {
	ifs.IVNic
	resources ifs.IResources
}

func (this *pushVnic) Resources() ifs.IResources { return this.resources }

// pushOf sends a notification of item to the user "user" over a real
// websocket and returns the message the browser gets.
func pushOf(t *testing.T, item interface{}) map[string]json.RawMessage {
	reg := registry.NewRegistry()
	reg.Register(item)
	vnic := &pushVnic{resources: &pushResources{registry: reg, introspector: introspecting.NewIntrospect(reg)}}
	manager := NewWebSocketManager(vnic)

	connected := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		manager.mu.Lock()
		manager.connections["user"] = &wsConn{conn: conn}
		manager.mu.Unlock()
		close(connected)
	}))
	defer server.Close()
	client, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	<-connected

	obj := object.NewEncode()
	obj.Add(item)
	manager.OnNotification(&l8notify.L8NotificationSet{
		ModelType:        "TestSecret",
		Type:             l8notify.L8NotificationType_Post,
		AaaIds:           map[string]bool{"user": true},
		NotificationList: []*l8notify.L8Notification{{NewValue: obj.Data()}},
	})

	client.SetReadDeadline(time.Now().Add(5 * time.Second))
	_, data, err := client.ReadMessage()
	if err != nil {
		t.Fatal(err)
	}
	msg := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &msg); err != nil {
		t.Fatal(err)
	}
	return msg
}

func TestPushHasNoSecrets(t *testing.T) {
	item := &testtypes.TestSecret{SecretId: "s1", Name: "n", Password: "p",
		Info: &testtypes.TestSecretSub{SubId: "i", Value: "v", Token: "t"}}
	msg := pushOf(t, item)
	record := string(msg["record"])
	if strings.Contains(record, `"p"`) || strings.Contains(record, `"t"`) {
		t.Fatalf("a secret was pushed: %s", record)
	}
	if !strings.Contains(record, `"name":"n"`) || !strings.Contains(record, `"value":"v"`) {
		t.Fatalf("a plain field is missing: %s", record)
	}
	if item.Password != "p" || item.Info.Token != "t" {
		t.Fatal("the notified item was changed")
	}
}

func TestPushWithoutSecretsIsWhole(t *testing.T) {
	msg := pushOf(t, &testtypes.TestOperational{OperationalId: "o1", Name: "n", Status: "up"})
	record := string(msg["record"])
	if !strings.Contains(record, `"status":"up"`) || !strings.Contains(record, `"name":"n"`) {
		t.Fatalf("a record without secrets must be pushed whole: %s", record)
	}
}
