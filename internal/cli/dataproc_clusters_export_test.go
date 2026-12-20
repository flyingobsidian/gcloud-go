package cli

import (
	"encoding/json"
	"testing"

	dataproc "google.golang.org/api/dataproc/v1"
)

func TestDPPrepareClusterExport(t *testing.T) {
	group := func() *dataproc.InstanceGroupConfig {
		return &dataproc.InstanceGroupConfig{NumInstances: 2, MachineTypeUri: "n2-standard-4",
			InstanceNames: []string{"vm-0"}, IsPreemptible: true, ManagedGroupConfig: &dataproc.ManagedGroupConfig{InstanceGroupManagerName: "m"}}
	}
	base := func() *dataproc.Cluster {
		return &dataproc.Cluster{
			ClusterName: "c", ProjectId: "p", ClusterUuid: "u",
			Status: &dataproc.ClusterStatus{State: "RUNNING"}, StatusHistory: []*dataproc.ClusterStatus{{State: "CREATING"}},
			Metrics: &dataproc.ClusterMetrics{}, Labels: map[string]string{"goog-dataproc-cluster-name": "c", "env": "prod"},
			Config: &dataproc.ClusterConfig{
				GceClusterConfig: &dataproc.GceClusterConfig{ZoneUri: "europe-west1-b"},
				LifecycleConfig:  &dataproc.LifecycleConfig{IdleStartTime: "t1", AutoDeleteTime: "t2", IdleDeleteTtl: "600s"},
				SoftwareConfig: &dataproc.SoftwareConfig{Properties: map[string]string{
					"hdfs:dfs.namenode.lifeline.rpc-address": "x", "master:k": "v", "spark:k": "v"}},
				MasterConfig: group(), WorkerConfig: group(),
				AuxiliaryNodeGroups: []*dataproc.AuxiliaryNodeGroup{{NodeGroup: &dataproc.NodeGroup{NodeGroupConfig: group()}}},
			},
		}
	}
	check := func(name string, c *dataproc.Cluster, want string) {
		t.Helper()
		dpPrepareClusterExport(c)
		b, _ := json.Marshal(c)
		if string(b) != want {
			t.Errorf("%s:\n got %s\nwant %s", name, b, want)
		}
	}

	g := `{"machineTypeUri":"n2-standard-4","numInstances":2}`
	check("regular", base(), `{"config":{"auxiliaryNodeGroups":[{"nodeGroup":{"nodeGroupConfig":`+g+`}}],`+
		`"gceClusterConfig":{"zoneUri":"europe-west1-b"},"lifecycleConfig":{"idleDeleteTtl":"600s"},"masterConfig":`+g+`,`+
		`"softwareConfig":{"properties":{"master:k":"v","spark:k":"v"}},"workerConfig":`+g+`},"labels":{"env":"prod"}}`)

	flex := base()
	flex.Config.WorkerFlexibleConfig = &dataproc.FlexibleInstanceGroupConfig{}
	flex.Config.SoftwareConfig.Properties = map[string]string{"master:k": "v", "primary_worker:k": "v"}
	check("flexible", flex, `{"config":{"auxiliaryNodeGroups":[{"nodeGroup":{"nodeGroupConfig":`+g+`}}],`+
		`"gceClusterConfig":{},"lifecycleConfig":{"idleDeleteTtl":"600s"},"softwareConfig":{},"workerFlexibleConfig":{}},"labels":{"env":"prod"}}`)
}
