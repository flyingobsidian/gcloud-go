package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type odbCall struct {
	method, path, query string
	body                map[string]any
}

// odbFakeAPI records calls. Operations come back done; GETs of resources
// return {"name": path}; list calls return two pages.
func odbFakeAPI(t *testing.T, calls *[]odbCall) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		c := odbCall{method: r.Method, path: r.URL.Path, query: r.URL.Query().Encode()}
		if len(data) > 0 {
			if err := json.Unmarshal(data, &c.body); err != nil {
				t.Errorf("request body %q: %v", data, err)
			}
		}
		*calls = append(*calls, c)
		w.Header().Set("Content-Type", "application/json")
		name := strings.TrimPrefix(r.URL.Path, "/v1/")
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(name, "/databaseConnections"):
			if r.URL.Query().Get("pageToken") == "" {
				w.Write([]byte(`{"databaseConnections":[{"name":"c1"}],"nextPageToken":"t2"}`))
			} else {
				w.Write([]byte(`{"databaseConnections":[{"name":"c2"}]}`))
			}
		case r.Method == http.MethodGet:
			w.Write([]byte(`{"name":"` + name + `","identityConnector":{"connectionState":"CONNECTED"},"labels":{"a":"1","b":"2"}}`))
		case strings.HasSuffix(name, ":test") || strings.HasSuffix(name, ":executeSql"):
			w.Write([]byte(`{"result":"ok"}`))
		default:
			w.Write([]byte(`{"name":"projects/p/locations/us-east4/operations/op1","done":true}`))
		}
	})
}

func TestOracleDatabaseRawCommands(t *testing.T) {
	var calls []odbCall
	newInv := newFakeAPIFactory(t, odbFakeAPI(t, &calls))
	dir := t.TempDir()
	cfg := filepath.Join(dir, "vmc.yaml")
	if err := os.WriteFile(cfg, []byte("identityConnectorDisabled: true\nodbDnsZone: projects/p/locations/us-east4/odbNetworks/n/odbDnsZones/z\n"), 0600); err != nil {
		t.Fatal(err)
	}
	const loc = "/v1/projects/p/locations/us-east4"
	for _, tc := range []struct {
		name       string
		args       []string
		want       []odbCall
		wantStderr string
		wantStdout string
	}{
		{
			name: "enable identity connector",
			args: []string{"cloud-vm-clusters", "enable-identity-connector", "vmc", "--location", "us-east4"},
			want: []odbCall{
				{http.MethodPost, loc + "/cloudVmClusters/vmc:enableIdentityConnector", "", map[string]any{}},
				{http.MethodGet, loc + "/cloudVmClusters/vmc", "", nil},
			},
			wantStderr: "Request issued for: [vmc]\nWaiting for operation [projects/p/locations/us-east4/operations/op1] to complete...done.\n",
			wantStdout: "CONNECTED",
		},
		{
			name: "disable identity connector async",
			args: []string{"exadb-vm-clusters", "disable-identity-connector", "evc", "--location", "us-east4", "--async"},
			want: []odbCall{
				{http.MethodPost, loc + "/exadbVmClusters/evc:disableIdentityConnector", "", map[string]any{}},
			},
			wantStderr: "Request issued for: [evc]\nCheck operation [projects/p/locations/us-east4/operations/op1] for status.\n",
		},
		{
			name: "database connection create",
			args: []string{"database-connections", "create", "c1", "--location", "us-east4",
				"--connection-string", "host:1521/svc", "--username", "admin",
				"--odb-network", "projects/p/locations/us-east4/odbNetworks/n", "--labels", "env=dev"},
			want: []odbCall{
				{http.MethodPost, loc + "/databaseConnections", "databaseConnectionId=c1", map[string]any{
					"connectionString": "host:1521/svc", "username": "admin",
					"odbNetwork": "projects/p/locations/us-east4/odbNetworks/n", "labels": map[string]any{"env": "dev"},
				}},
				{http.MethodGet, loc + "/databaseConnections/c1", "", nil},
			},
			wantStderr: "Create request issued for: [c1]\nWaiting for operation [projects/p/locations/us-east4/operations/op1] to complete...done.\nCreated databaseConnection [c1].\n",
		},
		{
			name: "database connection update",
			args: []string{"database-connections", "update", "c1", "--location", "us-east4",
				"--clear-wallet-secret-version", "--remove-labels", "a"},
			want: []odbCall{
				{http.MethodGet, loc + "/databaseConnections/c1", "", nil},
				{http.MethodPatch, loc + "/databaseConnections/c1", "updateMask=labels%2CwalletSecretVersion", map[string]any{
					"labels": map[string]any{"b": "2"},
				}},
				{http.MethodGet, loc + "/databaseConnections/c1", "", nil},
			},
			wantStderr: "Request issued for: [c1]\nWaiting for operation [projects/p/locations/us-east4/operations/op1] to complete...done.\nUpdated databaseConnection [c1].\n",
		},
		{
			name: "database connection delete",
			args: []string{"database-connections", "delete", "c1", "--location", "us-east4"},
			want: []odbCall{
				{http.MethodDelete, loc + "/databaseConnections/c1", "", nil},
			},
			wantStderr: "Delete request issued for: [c1]\nWaiting for operation [projects/p/locations/us-east4/operations/op1] to complete...done.\nDeleted databaseConnection [c1].\n",
		},
		{
			name: "database connection list",
			args: []string{"database-connections", "list", "--location", "us-east4"},
			want: []odbCall{
				{http.MethodGet, loc + "/databaseConnections", "", nil},
				{http.MethodGet, loc + "/databaseConnections", "pageToken=t2", nil},
			},
			wantStdout: "c2",
		},
		{
			name: "execute sql",
			args: []string{"database-connections", "execute-sql", "c1", "--location", "us-east4",
				"--sql-statement", "SELECT * FROM t WHERE a = :a AND b = :b",
				"--params", "name=a,value=10", "--params", `name=b,value="ACTIVE",typeName=VARCHAR2`},
			want: []odbCall{
				{http.MethodPost, loc + "/databaseConnections/c1:executeSql", "", map[string]any{
					"sqlStatement": "SELECT * FROM t WHERE a = :a AND b = :b",
					"params": []any{
						map[string]any{"name": "a", "value": float64(10)},
						map[string]any{"name": "b", "value": "ACTIVE", "typeName": "VARCHAR2"},
					},
				}},
			},
			wantStdout: "result: ok",
		},
		{
			name: "test connection",
			args: []string{"database-connections", "test", "c1", "--location", "us-east4"},
			want: []odbCall{{http.MethodPost, loc + "/databaseConnections/c1:test", "", map[string]any{}}},
		},
		{
			name: "odb network update psc",
			args: []string{"odb-networks", "update", "n", "--location", "us-east4", "--async",
				"--psc-interface-config-network-attachment", "projects/p/regions/us-east4/networkAttachments/na"},
			want: []odbCall{
				{http.MethodPatch, loc + "/odbNetworks/n", "updateMask=serviceConnectivityConfig.pscInterfaceConfig.networkAttachment", map[string]any{
					"serviceConnectivityConfig": map[string]any{"pscInterfaceConfig": map[string]any{"networkAttachment": "projects/p/regions/us-east4/networkAttachments/na"}},
				}},
			},
		},
		{
			name: "odb network clear service connectivity",
			args: []string{"odb-networks", "update", "n", "--location", "us-east4", "--async", "--clear-service-connectivity-config"},
			want: []odbCall{
				{http.MethodPatch, loc + "/odbNetworks/n", "updateMask=serviceConnectivityConfig", map[string]any{}},
			},
		},
		{
			name: "odb network update psc short id with region",
			args: []string{"odb-networks", "update", "n", "--location", "us-east4", "--async",
				"--psc-interface-config-network-attachment", "na", "--region", "us-east4"},
			want: []odbCall{
				{http.MethodPatch, loc + "/odbNetworks/n", "updateMask=serviceConnectivityConfig.pscInterfaceConfig.networkAttachment", map[string]any{
					"serviceConnectivityConfig": map[string]any{"pscInterfaceConfig": map[string]any{"networkAttachment": "projects/p/regions/us-east4/networkAttachments/na"}},
				}},
			},
		},
		{
			name: "odb network clear psc attachment",
			args: []string{"odb-networks", "update", "n", "--location", "us-east4", "--async", "--clear-psc-interface-config-network-attachment"},
			want: []odbCall{
				{http.MethodPatch, loc + "/odbNetworks/n", "updateMask=serviceConnectivityConfig.pscInterfaceConfig.networkAttachment", map[string]any{}},
			},
		},
		{
			name: "odb dns zone update labels",
			args: []string{"odb-networks", "odb-dns-zones", "update", "z", "--location", "us-east4", "--odb-network", "n",
				"--update-labels", "c=3", "--remove-labels", "a"},
			want: []odbCall{
				{http.MethodGet, loc + "/odbNetworks/n/odbDnsZones/z", "", nil},
				{http.MethodPatch, loc + "/odbNetworks/n/odbDnsZones/z", "updateMask=labels", map[string]any{
					"labels": map[string]any{"b": "2", "c": "3"},
				}},
				{http.MethodGet, loc + "/odbNetworks/n/odbDnsZones/z", "", nil},
			},
			wantStderr: "Request issued for: [z]\nWaiting for operation [projects/p/locations/us-east4/operations/op1] to complete...done.\nUpdated odbDnsZone [z].\n",
		},
		{
			name:       "locations describe",
			args:       []string{"locations", "describe", "us-east4"},
			want:       []odbCall{{http.MethodGet, loc, "", nil}},
			wantStdout: "name: projects/p/locations/us-east4",
		},
		{
			name: "locations list",
			args: []string{"locations", "list"},
			want: []odbCall{{http.MethodGet, "/v1/projects/p/locations", "", nil}},
		},
		{
			name: "odb dns zone create",
			args: []string{"odb-networks", "odb-dns-zones", "create", "z", "--location", "us-east4",
				"--odb-network", "n", "--domain", "example.com", "--async"},
			want: []odbCall{
				{http.MethodPost, loc + "/odbNetworks/n/odbDnsZones", "odbDnsZoneId=z", map[string]any{"domain": "example.com"}},
			},
			wantStderr: "Create request issued for: [z]\nCheck operation",
		},
		{
			name: "flex components list",
			args: []string{"flex-components", "list", "--location", "us-east4", "--filter", "shape=X"},
			want: []odbCall{{http.MethodGet, loc + "/flexComponents", "filter=shape%3DX", nil}},
		},
		{
			name: "cloud vm cluster create keeps new fields",
			args: []string{"cloud-vm-clusters", "create", "vmc", "--location", "us-east4", "--config-file", cfg},
			want: []odbCall{
				{http.MethodPost, loc + "/cloudVmClusters", "cloudVmClusterId=vmc", map[string]any{
					"identityConnectorDisabled": true,
					"odbDnsZone":                "projects/p/locations/us-east4/odbNetworks/n/odbDnsZones/z",
				}},
			},
			wantStdout: "Create cloud VM cluster [vmc] initiated (operation: projects/p/locations/us-east4/operations/op1).",
		},
		{
			name:       "cloud vm cluster describe shows new fields",
			args:       []string{"cloud-vm-clusters", "describe", "vmc", "--location", "us-east4"},
			want:       []odbCall{{http.MethodGet, loc + "/cloudVmClusters/vmc", "", nil}},
			wantStdout: "connectionState: CONNECTED",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls = nil
			inv, stdout, stderr := newInv()
			args := append([]string{"oracle-database"}, tc.args...)
			if err := runInvocation(inv, append(args, "--project", "p")...); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(calls, tc.want) {
				t.Errorf("calls = %+v\nwant    %+v", calls, tc.want)
			}
			if !strings.HasPrefix(stderr.String(), tc.wantStderr) {
				t.Errorf("stderr = %q, want prefix %q", stderr.String(), tc.wantStderr)
			}
			if !strings.Contains(stdout.String(), tc.wantStdout) {
				t.Errorf("stdout = %q, want %q", stdout.String(), tc.wantStdout)
			}
		})
	}
}

func TestOracleDatabaseRawCommandsRegistered(t *testing.T) {
	root := newOracleDatabaseCmds(legacyTestInvocation()).oracleDatabaseCmd
	for _, path := range [][]string{
		{"cloud-vm-clusters", "enable-identity-connector"}, {"cloud-vm-clusters", "disable-identity-connector"},
		{"exadb-vm-clusters", "enable-identity-connector"}, {"exadb-vm-clusters", "disable-identity-connector"},
		{"database-connections", "execute-sql"}, {"db-system-compute-performances", "list"},
		{"flex-components", "list"}, {"odb-networks", "update"}, {"odb-networks", "odb-dns-zones", "list"},
		{"odb-networks", "odb-dns-zones", "update"}, {"locations", "describe"}, {"locations", "list"},
	} {
		if c, _, err := root.Find(path); err != nil || c.Name() != path[len(path)-1] {
			t.Errorf("oracle-database %s not registered", strings.Join(path, " "))
		}
	}
}

func TestOracleDatabaseRawUpdateErrors(t *testing.T) {
	var calls []odbCall
	newInv := newFakeAPIFactory(t, odbFakeAPI(t, &calls))
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"odb-networks", "update", "n", "--location", "us-east4", "--psc-interface-config-network-attachment", "na"},
			"Error parsing [psc_interface_config_network_attachment].\nThe [networkAttachment] resource is not properly specified.\n" +
				"Failed to find attribute [region]. The attribute can be set in the following ways:\n" +
				"- provide the argument `--psc-interface-config-network-attachment` on the command line with a fully specified name\n" +
				"- provide the argument `--region` on the command line"},
		{[]string{"odb-networks", "update", "n", "--location", "us-east4", "--psc-interface-config-network-attachment", "na",
			"--clear-psc-interface-config-network-attachment"},
			"argument --clear-psc-interface-config-network-attachment: At most one of --clear-psc-interface-config-network-attachment | --psc-interface-config-network-attachment can be specified."},
		{[]string{"odb-networks", "odb-dns-zones", "update", "z", "--location", "us-east4", "--odb-network", "n"},
			"Must specify at least one valid parameter to update."},
	} {
		calls = nil
		inv, _, _ := newInv()
		err := runInvocation(inv, append(append([]string{"oracle-database"}, tc.args...), "--project", "p")...)
		if err == nil || err.Error() != tc.want {
			t.Errorf("%v: err = %v, want %q", tc.args, err, tc.want)
		}
		if len(calls) != 0 {
			t.Errorf("%v: calls = %v, want none", tc.args, calls)
		}
	}
}
