// SPDX-License-Identifier: Apache-2.0
// Copyright 2024 Cloudbase Solutions SRL
//
//	Licensed under the Apache License, Version 2.0 (the "License"); you may
//	not use this file except in compliance with the License. You may obtain
//	a copy of the License at
//
//	     http://www.apache.org/licenses/LICENSE-2.0
//
//	Unless required by applicable law or agreed to in writing, software
//	distributed under the License is distributed on an "AS IS" BASIS, WITHOUT
//	WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. See the
//	License for the specific language governing permissions and limitations
//	under the License.

package client

import (
	"context"
	"fmt"
	"testing"

	compute "cloud.google.com/go/compute/apiv1"
	"cloud.google.com/go/compute/apiv1/computepb"
	"github.com/cloudbase/garm-provider-common/params"
	"github.com/cloudbase/garm-provider-gcp/config"
	"github.com/cloudbase/garm-provider-gcp/internal/spec"
	"github.com/cloudbase/garm-provider-gcp/internal/util"
	"github.com/googleapis/gax-go/v2"
	"github.com/googleapis/gax-go/v2/apierror"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/googleapi"
	"google.golang.org/protobuf/proto"
)

func TestCreateInstanceLinux(t *testing.T) {
	ctx := context.Background()
	mockClient := new(MockGcpClient)
	WaitOp = func(op *compute.Operation, ctx context.Context, opts ...gax.CallOption) error {
		return nil
	}
	gcpCli := &GcpCli{
		cfg: &config.Config{
			Zone:             "europe-west1-d",
			ProjectId:        "my-project",
			NetworkID:        "my-network",
			SubnetworkID:     "my-subnetwork",
			CredentialsFile:  "path/to/credentials.json",
			ExternalIPAccess: true,
		},
		client: mockClient,
	}

	mockOperation := &compute.Operation{}
	mockClient.On("Insert", mock.Anything, mock.Anything, mock.Anything).Return(mockOperation, nil)
	spec.DefaultCloudConfigFunc = func(bootstrapParams params.BootstrapInstance, tools params.RunnerApplicationDownload, runnerName string) (string, error) {
		return "MockUserData", nil
	}

	spec := &spec.RunnerSpec{
		Zone: "europe-west1-d",
		Tools: params.RunnerApplicationDownload{
			OS:           proto.String("linux"),
			Architecture: proto.String("amd64"),
			DownloadURL:  proto.String("MockURL"),
			Filename:     proto.String("garm-runner"),
		},
		NetworkID:      "my-network",
		SubnetworkID:   "my-subnetwork",
		ControllerID:   "my-controller",
		NicType:        "VIRTIO_NET",
		DiskSize:       50,
		CustomLabels:   map[string]string{"key1": "value1"},
		NetworkTags:    []string{"tag1", "tag2"},
		SourceSnapshot: "projects/garm-testing/global/snapshots/garm-snapshot",
		BootstrapParams: params.BootstrapInstance{
			Name:   "garm-instance",
			Flavor: "n1-standard-1",
			Image:  "projects/garm-testing/global/images/garm-image",
			OSType: params.Linux,
			OSArch: "amd64",
		},
	}

	expectedInstance := &computepb.Instance{
		Name: proto.String("garm-instance"),
		Metadata: &computepb.Metadata{
			Items: []*computepb.Items{
				{
					Key:   proto.String("runner_name"),
					Value: proto.String("garm-instance"),
				},
				{
					Key:   proto.String(linuxUserData),
					Value: proto.String("MockUserData"),
				},
			},
		},
	}
	result, err := gcpCli.CreateInstance(ctx, spec)
	assert.NoError(t, err)
	assert.Equal(t, expectedInstance.Name, result.Name)
	for key, value := range expectedInstance.Metadata.Items {
		assert.Equal(t, *expectedInstance.Metadata.Items[key].Key, *value.Key)
		assert.Equal(t, *expectedInstance.Metadata.Items[key].Value, *value.Value)
	}
	mockClient.AssertExpectations(t)
}

func TestCreateInstanceWindows(t *testing.T) {
	ctx := context.Background()
	mockClient := new(MockGcpClient)
	WaitOp = func(op *compute.Operation, ctx context.Context, opts ...gax.CallOption) error {
		return nil
	}
	gcpCli := &GcpCli{
		cfg: &config.Config{
			Zone:             "europe-west1-d",
			ProjectId:        "my-project",
			NetworkID:        "my-network",
			SubnetworkID:     "my-subnetwork",
			CredentialsFile:  "path/to/credentials.json",
			ExternalIPAccess: true,
		},
		client: mockClient,
	}

	mockOperation := &compute.Operation{}
	mockClient.On("Insert", mock.Anything, mock.Anything, mock.Anything).Return(mockOperation, nil)
	spec.DefaultRunnerInstallScriptFunc = func(bootstrapParams params.BootstrapInstance, tools params.RunnerApplicationDownload, runnerName string) ([]byte, error) {
		return []byte("MockUserData"), nil
	}

	spec := &spec.RunnerSpec{
		Zone: "europe-west1-d",
		Tools: params.RunnerApplicationDownload{
			OS:           proto.String("windows"),
			Architecture: proto.String("amd64"),
			DownloadURL:  proto.String("MockURL"),
			Filename:     proto.String("garm-runner"),
		},
		NetworkID:      "my-network",
		SubnetworkID:   "my-subnetwork",
		ControllerID:   "my-controller",
		NicType:        "VIRTIO_NET",
		DiskSize:       50,
		CustomLabels:   map[string]string{"key1": "value1"},
		NetworkTags:    []string{"tag1", "tag2"},
		SourceSnapshot: "projects/garm-testing/global/snapshots/garm-snapshot",
		SSHKeys:        "MockSSHKey",
		BootstrapParams: params.BootstrapInstance{
			Name:   "garm-instance",
			Flavor: "n1-standard-1",
			Image:  "projects/garm-testing/global/images/garm-image",
			OSType: params.Windows,
			OSArch: "amd64",
		},
	}

	expectedInstance := &computepb.Instance{
		Name: proto.String("garm-instance"),
		Metadata: &computepb.Metadata{
			Items: []*computepb.Items{
				{
					Key:   proto.String("runner_name"),
					Value: proto.String("garm-instance"),
				},
				{
					Key:   proto.String(windowsStartupScript),
					Value: proto.String("MockUserData"),
				},
				{
					Key:   proto.String("ssh-keys"),
					Value: proto.String("MockSSHKey"),
				},
				{
					Key:   proto.String("enable-windows-ssh"),
					Value: proto.String("TRUE"),
				},
			},
		},
	}
	result, err := gcpCli.CreateInstance(ctx, spec)
	assert.NoError(t, err)
	assert.Equal(t, expectedInstance.Name, result.Name)
	for key, value := range expectedInstance.Metadata.Items {
		assert.Equal(t, *expectedInstance.Metadata.Items[key].Key, *value.Key)
		assert.Equal(t, *expectedInstance.Metadata.Items[key].Value, *value.Value)
	}
	mockClient.AssertExpectations(t)
}

func TestCreateInstanceScheduling(t *testing.T) {
	tests := []struct {
		name               string
		spot               bool
		maxRunDuration     int64
		expectedScheduling *computepb.Scheduling
	}{
		{
			name:               "Standard",
			expectedScheduling: nil,
		},
		{
			// Spec validation rejects this combination; the client ignores it.
			name:           "StandardWithMaxRunDuration",
			maxRunDuration: 3600,
			expectedScheduling: &computepb.Scheduling{
				InstanceTerminationAction: proto.String("DELETE"),
				MaxRunDuration: &computepb.Duration{
					Seconds: proto.Int64(3600),
				},
			},
		},
		{
			name: "Spot",
			spot: true,
			expectedScheduling: &computepb.Scheduling{
				ProvisioningModel:         proto.String("SPOT"),
				InstanceTerminationAction: proto.String("DELETE"),
				AutomaticRestart:          proto.Bool(false),
				OnHostMaintenance:         proto.String("TERMINATE"),
			},
		},
		{
			name:           "SpotWithMaxRunDuration",
			spot:           true,
			maxRunDuration: 3600,
			expectedScheduling: &computepb.Scheduling{
				ProvisioningModel:         proto.String("SPOT"),
				InstanceTerminationAction: proto.String("DELETE"),
				AutomaticRestart:          proto.Bool(false),
				OnHostMaintenance:         proto.String("TERMINATE"),
				MaxRunDuration: &computepb.Duration{
					Seconds: proto.Int64(3600),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(MockGcpClient)
			WaitOp = func(op *compute.Operation, ctx context.Context, opts ...gax.CallOption) error {
				return nil
			}
			gcpCli := &GcpCli{
				cfg: &config.Config{
					Zone:         "europe-west1-d",
					ProjectId:    "my-project",
					NetworkID:    "my-network",
					SubnetworkID: "my-subnetwork",
				},
				client: mockClient,
			}

			var insertReq *computepb.InsertInstanceRequest
			mockClient.On("Insert", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
				insertReq = args.Get(1).(*computepb.InsertInstanceRequest)
			}).Return(&compute.Operation{}, nil)
			spec.DefaultCloudConfigFunc = func(bootstrapParams params.BootstrapInstance, tools params.RunnerApplicationDownload, runnerName string) (string, error) {
				return "MockUserData", nil
			}

			runnerSpec := &spec.RunnerSpec{
				Zone:           "europe-west1-d",
				NetworkID:      "my-network",
				SubnetworkID:   "my-subnetwork",
				ControllerID:   "my-controller",
				NicType:        "VIRTIO_NET",
				DiskSize:       50,
				CustomLabels:   map[string]string{"key1": "value1"},
				Spot:           tt.spot,
				MaxRunDuration: tt.maxRunDuration,
				BootstrapParams: params.BootstrapInstance{
					Name:   "garm-instance",
					Flavor: "n1-standard-1",
					Image:  "projects/garm-testing/global/images/garm-image",
					OSType: params.Linux,
					OSArch: "amd64",
				},
			}

			_, err := gcpCli.CreateInstance(context.Background(), runnerSpec)
			require.NoError(t, err)
			require.NotNil(t, insertReq)
			scheduling := insertReq.InstanceResource.Scheduling
			if tt.expectedScheduling == nil {
				require.Nil(t, scheduling)
			} else {
				require.True(t, proto.Equal(tt.expectedScheduling, scheduling), "unexpected scheduling: %v", scheduling)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

func TestCreateInstanceRegionalSpotMaxRunDuration(t *testing.T) {
	ctx := context.Background()
	mockClient := new(MockGcpClient)
	mockRegionalClient := new(MockRegionalGcpClient)
	WaitOp = func(op *compute.Operation, ctx context.Context, opts ...gax.CallOption) error {
		return nil
	}
	gcpCli := &GcpCli{
		cfg: &config.Config{
			Zone:                    "us-central1-a",
			ProjectId:               "my-project",
			NetworkID:               "my-network",
			SubnetworkID:            "my-subnetwork",
			EnableRegionalPlacement: true,
		},
		client:       mockClient,
		regionClient: mockRegionalClient,
	}
	spec.DefaultCloudConfigFunc = func(bootstrapParams params.BootstrapInstance, tools params.RunnerApplicationDownload, runnerName string) (string, error) {
		return "MockUserData", nil
	}

	notFound, _ := apierror.FromError(&googleapi.Error{
		Code: 404,
	})
	created := &computepb.Instance{
		Name: proto.String("garm-instance"),
		Labels: map[string]string{
			"key1":                      "value1",
			util.RegionalPlacementLabel: "true",
		},
	}
	var bulkInsertReq *computepb.BulkInsertRegionInstanceRequest
	// The instance does not exist before the bulk insert and exists after it.
	mockClient.On("Get", mock.Anything, mock.Anything, mock.Anything).Return((*computepb.Instance)(nil), notFound).Once()
	mockRegionalClient.On("BulkInsert", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		bulkInsertReq = args.Get(1).(*computepb.BulkInsertRegionInstanceRequest)
	}).Return(&compute.Operation{}, nil).Once()
	mockClient.On("Get", mock.Anything, mock.Anything, mock.Anything).Return(created, nil).Once()

	runnerSpec := &spec.RunnerSpec{
		Zone:         "us-central1-a",
		NetworkID:    "my-network",
		SubnetworkID: "my-subnetwork",
		ControllerID: "my-controller",
		NicType:      "VIRTIO_NET",
		DiskSize:     50,
		CustomLabels: map[string]string{"key1": "value1"},
		RegionalPlacement: &spec.RegionalPlacement{
			Zones: []string{"us-central1-a"},
		},
		Spot:           true,
		MaxRunDuration: 7200,
		BootstrapParams: params.BootstrapInstance{
			Name:   "garm-instance",
			Flavor: "n1-standard-1",
			Image:  "projects/garm-testing/global/images/garm-image",
			OSType: params.Linux,
			OSArch: "amd64",
		},
	}

	_, err := gcpCli.CreateInstance(ctx, runnerSpec)
	require.NoError(t, err)
	require.NotNil(t, bulkInsertReq)
	scheduling := bulkInsertReq.BulkInsertInstanceResourceResource.InstanceProperties.Scheduling
	require.NotNil(t, scheduling)
	require.Equal(t, "SPOT", scheduling.GetProvisioningModel())
	require.Equal(t, "DELETE", scheduling.GetInstanceTerminationAction())
	require.False(t, scheduling.GetAutomaticRestart())
	require.Equal(t, "TERMINATE", scheduling.GetOnHostMaintenance())
	require.EqualValues(t, 7200, scheduling.GetMaxRunDuration().GetSeconds())
	mockClient.AssertExpectations(t)
	mockRegionalClient.AssertExpectations(t)
}

// capacityError is the error the compute client returns for a failed operation
// with this code.
func capacityError(code string) error {
	opErr := &computepb.Error{Errors: []*computepb.Errors{{
		Code:    proto.String(code),
		Message: proto.String("The zone does not have enough resources available to fulfill the request."),
	}}}
	err, _ := apierror.FromError(&googleapi.Error{
		Code:    503,
		Message: fmt.Sprintf("%s: %v", "Service Unavailable", opErr),
	})
	return err
}

func spotFallbackRunnerSpec(spotFallback bool) *spec.RunnerSpec {
	return &spec.RunnerSpec{
		Zone:           "europe-west3-a",
		NetworkID:      "my-network",
		SubnetworkID:   "my-subnetwork",
		ControllerID:   "my-controller",
		NicType:        "VIRTIO_NET",
		DiskSize:       50,
		CustomLabels:   map[string]string{"key1": "value1"},
		Spot:           true,
		SpotFallback:   spotFallback,
		MaxRunDuration: 10800,
		BootstrapParams: params.BootstrapInstance{
			Name:   "garm-instance",
			Flavor: "t2d-standard-4",
			Image:  "projects/garm-testing/global/images/garm-image",
			OSType: params.Linux,
			OSArch: "amd64",
		},
	}
}

func TestCreateInstanceSpotFallback(t *testing.T) {
	standardScheduling := &computepb.Scheduling{
		InstanceTerminationAction: proto.String("DELETE"),
		MaxRunDuration:            &computepb.Duration{Seconds: proto.Int64(10800)},
	}
	tests := []struct {
		name         string
		spotFallback bool
		// The results of waiting on each insert operation, in order.
		waitErrs    []error
		wantInserts int
		errString   string
	}{
		{
			name:         "ZoneStockoutCreatesStandardInstance",
			spotFallback: true,
			waitErrs:     []error{capacityError("ZONE_RESOURCE_POOL_EXHAUSTED"), nil},
			wantInserts:  2,
		},
		{
			name:         "ZoneStockoutWithDetailsCreatesStandardInstance",
			spotFallback: true,
			waitErrs:     []error{capacityError("ZONE_RESOURCE_POOL_EXHAUSTED_WITH_DETAILS"), nil},
			wantInserts:  2,
		},
		{
			name:         "RegionStockoutWithDetailsCreatesStandardInstance",
			spotFallback: true,
			waitErrs:     []error{capacityError("REGION_RESOURCE_POOL_EXHAUSTED_WITH_DETAILS"), nil},
			wantInserts:  2,
		},
		{
			name:         "PoolCapacityInsufficientCreatesStandardInstance",
			spotFallback: true,
			waitErrs:     []error{capacityError("POOL_CAPACITY_INSUFFICIENT"), nil},
			wantInserts:  2,
		},
		{
			name:        "StockoutWithoutSpotFallbackFails",
			waitErrs:    []error{capacityError("ZONE_RESOURCE_POOL_EXHAUSTED")},
			wantInserts: 1,
			errString:   "ZONE_RESOURCE_POOL_EXHAUSTED",
		},
		{
			name:         "QuotaErrorIsNoStockout",
			spotFallback: true,
			waitErrs:     []error{capacityError("QUOTA_EXCEEDED")},
			wantInserts:  1,
			errString:    "QUOTA_EXCEEDED",
		},
		{
			name:         "StandardInstanceFailsToo",
			spotFallback: true,
			waitErrs:     []error{capacityError("ZONE_RESOURCE_POOL_EXHAUSTED"), capacityError("ZONE_RESOURCE_POOL_EXHAUSTED")},
			wantInserts:  2,
			errString:    "the standard instance failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(MockGcpClient)
			waits := 0
			WaitOp = func(op *compute.Operation, ctx context.Context, opts ...gax.CallOption) error {
				err := tt.waitErrs[waits]
				waits++
				return err
			}
			gcpCli := &GcpCli{
				cfg: &config.Config{
					Zone:         "europe-west3-a",
					ProjectId:    "my-project",
					NetworkID:    "my-network",
					SubnetworkID: "my-subnetwork",
				},
				client: mockClient,
			}
			spec.DefaultCloudConfigFunc = func(bootstrapParams params.BootstrapInstance, tools params.RunnerApplicationDownload, runnerName string) (string, error) {
				return "MockUserData", nil
			}
			// The provider reuses one instance resource, so keep a copy of each request.
			var inserted []*computepb.Instance
			mockClient.On("Insert", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
				req := args.Get(1).(*computepb.InsertInstanceRequest)
				inserted = append(inserted, proto.Clone(req.InstanceResource).(*computepb.Instance))
			}).Return(&compute.Operation{}, nil)
			runnerSpec := spotFallbackRunnerSpec(tt.spotFallback)

			instance, err := gcpCli.CreateInstance(context.Background(), runnerSpec)

			require.Len(t, inserted, tt.wantInserts)
			require.Equal(t, "SPOT", inserted[0].GetScheduling().GetProvisioningModel())
			require.NotContains(t, inserted[0].GetLabels(), "spot_fallback")
			if tt.errString != "" {
				require.ErrorContains(t, err, tt.errString)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, instance)
			standard := inserted[1]
			require.Equal(t, inserted[0].GetName(), standard.GetName())
			require.True(t, proto.Equal(standardScheduling, standard.GetScheduling()), "unexpected scheduling: %v", standard.GetScheduling())
			require.Equal(t, "true", standard.GetLabels()["spot_fallback"])
			require.Equal(t, "value1", standard.GetLabels()["key1"])
			require.NotContains(t, runnerSpec.CustomLabels, "spot_fallback", "the pool's labels must stay unchanged")
		})
	}
}

func TestCreateInstanceSpotFallbackOnRefusedInsert(t *testing.T) {
	mockClient := new(MockGcpClient)
	WaitOp = func(op *compute.Operation, ctx context.Context, opts ...gax.CallOption) error {
		return nil
	}
	gcpCli := &GcpCli{
		cfg: &config.Config{
			Zone:         "europe-west3-a",
			ProjectId:    "my-project",
			NetworkID:    "my-network",
			SubnetworkID: "my-subnetwork",
		},
		client: mockClient,
	}
	spec.DefaultCloudConfigFunc = func(bootstrapParams params.BootstrapInstance, tools params.RunnerApplicationDownload, runnerName string) (string, error) {
		return "MockUserData", nil
	}
	var provisioning []string
	record := func(args mock.Arguments) {
		req := args.Get(1).(*computepb.InsertInstanceRequest)
		provisioning = append(provisioning, req.InstanceResource.GetScheduling().GetProvisioningModel())
	}
	// Compute Engine can refuse the insert itself rather than fail its operation.
	mockClient.On("Insert", mock.Anything, mock.Anything, mock.Anything).Run(record).
		Return((*compute.Operation)(nil), capacityError("ZONE_RESOURCE_POOL_EXHAUSTED")).Once()
	mockClient.On("Insert", mock.Anything, mock.Anything, mock.Anything).Run(record).
		Return(&compute.Operation{}, nil).Once()

	_, err := gcpCli.CreateInstance(context.Background(), spotFallbackRunnerSpec(true))

	require.NoError(t, err)
	require.Equal(t, []string{"SPOT", ""}, provisioning)
	mockClient.AssertExpectations(t)
}

func TestCreateInstanceRegionalSpotFallback(t *testing.T) {
	mockClient := new(MockGcpClient)
	mockRegionalClient := new(MockRegionalGcpClient)
	waits := 0
	WaitOp = func(op *compute.Operation, ctx context.Context, opts ...gax.CallOption) error {
		waits++
		if waits == 1 {
			return capacityError("REGION_RESOURCE_POOL_EXHAUSTED_WITH_DETAILS")
		}
		return nil
	}
	gcpCli := &GcpCli{
		cfg: &config.Config{
			Zone:                    "europe-west3-a",
			ProjectId:               "my-project",
			NetworkID:               "my-network",
			SubnetworkID:            "my-subnetwork",
			EnableRegionalPlacement: true,
		},
		client:       mockClient,
		regionClient: mockRegionalClient,
	}
	spec.DefaultCloudConfigFunc = func(bootstrapParams params.BootstrapInstance, tools params.RunnerApplicationDownload, runnerName string) (string, error) {
		return "MockUserData", nil
	}
	notFound, _ := apierror.FromError(&googleapi.Error{Code: 404})
	created := &computepb.Instance{
		Name: proto.String("garm-instance"),
		Labels: map[string]string{
			"key1":                      "value1",
			util.RegionalPlacementLabel: "true",
			"spot_fallback":             "true",
		},
	}
	var requests []*computepb.BulkInsertRegionInstanceRequest
	inZone := func(zone string) any {
		return mock.MatchedBy(func(req *computepb.GetInstanceRequest) bool { return req.GetZone() == zone })
	}
	// Each lookup searches both zones. Neither attempt finds an instance before its bulk insert; after the
	// second, the instance is in europe-west3-a.
	mockClient.On("Get", mock.Anything, inZone("europe-west3-a"), mock.Anything).Return((*computepb.Instance)(nil), notFound).Twice()
	mockClient.On("Get", mock.Anything, inZone("europe-west3-b"), mock.Anything).Return((*computepb.Instance)(nil), notFound).Times(3)
	mockRegionalClient.On("BulkInsert", mock.Anything, mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		requests = append(requests, proto.Clone(args.Get(1).(*computepb.BulkInsertRegionInstanceRequest)).(*computepb.BulkInsertRegionInstanceRequest))
	}).Return(&compute.Operation{}, nil).Twice()
	mockClient.On("Get", mock.Anything, inZone("europe-west3-a"), mock.Anything).Return(created, nil).Once()
	runnerSpec := spotFallbackRunnerSpec(true)
	runnerSpec.MaxRunDuration = 7200
	runnerSpec.RegionalPlacement = &spec.RegionalPlacement{Zones: []string{"europe-west3-a", "europe-west3-b"}}

	instance, err := gcpCli.CreateInstance(context.Background(), runnerSpec)

	require.NoError(t, err)
	require.Equal(t, created, instance)
	require.Len(t, requests, 2)
	spot := requests[0].BulkInsertInstanceResourceResource.InstanceProperties
	standard := requests[1].BulkInsertInstanceResourceResource.InstanceProperties
	require.Equal(t, "SPOT", spot.GetScheduling().GetProvisioningModel())
	require.Empty(t, standard.GetScheduling().GetProvisioningModel())
	require.Equal(t, "DELETE", standard.GetScheduling().GetInstanceTerminationAction())
	require.EqualValues(t, 7200, standard.GetScheduling().GetMaxRunDuration().GetSeconds())
	require.Equal(t, "true", standard.GetLabels()["spot_fallback"])
	require.NotEqual(t, requests[0].GetRequestId(), requests[1].GetRequestId())
	mockClient.AssertExpectations(t)
	mockRegionalClient.AssertExpectations(t)
}

func TestGetInstance(t *testing.T) {
	ctx := context.Background()
	mockClient := new(MockGcpClient)
	gcpCli := &GcpCli{
		cfg: &config.Config{
			Zone:             "europe-west1-d",
			ProjectId:        "my-project",
			NetworkID:        "my-network",
			SubnetworkID:     "my-subnetwork",
			CredentialsFile:  "path/to/credentials.json",
			ExternalIPAccess: true,
		},
		client: mockClient,
	}

	instanceName := "garm-instance"
	expectedInstance := &computepb.Instance{
		Name:   proto.String(instanceName),
		Status: proto.String("RUNNING"),
	}

	mockClient.On("Get", ctx, &computepb.GetInstanceRequest{
		Project:  gcpCli.cfg.ProjectId,
		Zone:     gcpCli.cfg.Zone,
		Instance: util.GetInstanceName(instanceName),
	}, mock.Anything).Return(expectedInstance, nil)

	resultInstance, err := gcpCli.GetInstance(ctx, instanceName)
	assert.NoError(t, err)
	assert.Equal(t, expectedInstance, resultInstance)

	mockClient.AssertExpectations(t)
}

func TestListDescribedInstances(t *testing.T) {
	ctx := context.Background()
	mockClient := new(MockGcpClient)
	gcpCli := &GcpCli{
		cfg: &config.Config{
			Zone:             "europe-west1-d",
			ProjectId:        "my-project",
			NetworkID:        "my-network",
			SubnetworkID:     "my-subnetwork",
			CredentialsFile:  "path/to/credentials.json",
			ExternalIPAccess: true,
		},
		client: mockClient,
	}
	poolID := "garm-pool"
	expectedInstances := []*computepb.Instance{
		{
			Name:   proto.String("garm-instance-1"),
			Status: proto.String("RUNNING"),
			Labels: map[string]string{
				"garmpoolid": poolID,
			},
		},
		{
			Name:   proto.String("garm-instance-2"),
			Status: proto.String("RUNNING"),
			Labels: map[string]string{
				"garmpoolid": poolID,
			},
		},
		{
			Name:   proto.String("garm-instance-3"),
			Status: proto.String("TERMINATED"),
			Labels: map[string]string{
				"garmpoolid": poolID,
			},
		},
		{
			Name:   proto.String("garm-instance-4"),
			Status: proto.String("RUNNING"),
		},
	}
	it := 0
	NextIt = func(*compute.InstanceIterator) (*computepb.Instance, error) {
		if it < len(expectedInstances) {
			it++
			return expectedInstances[it-1], nil
		}
		return nil, nil
	}

	mockClient.On("List", ctx, &computepb.ListInstancesRequest{
		Project: gcpCli.cfg.ProjectId,
		Zone:    gcpCli.cfg.Zone,
		Filter:  proto.String("labels.garmpoolid=garm-pool"),
	}, mock.Anything).Return(&compute.InstanceIterator{}, nil)

	resultInstances, err := gcpCli.ListDescribedInstances(ctx, poolID)
	assert.NoError(t, err)
	assert.Equal(t, expectedInstances, resultInstances)

}

func TestDeleteInstance(t *testing.T) {
	ctx := context.Background()
	mockClient := new(MockGcpClient)
	WaitOp = func(op *compute.Operation, ctx context.Context, opts ...gax.CallOption) error {
		return nil
	}
	gcpCli := &GcpCli{
		cfg: &config.Config{
			Zone:             "europe-west1-d",
			ProjectId:        "my-project",
			NetworkID:        "my-network",
			SubnetworkID:     "my-subnetwork",
			CredentialsFile:  "path/to/credentials.json",
			ExternalIPAccess: true,
		},
		client: mockClient,
	}

	instanceName := "garm-instance"
	mockOperation := &compute.Operation{}
	mockClient.On("Delete", ctx, &computepb.DeleteInstanceRequest{
		Project:  gcpCli.cfg.ProjectId,
		Zone:     gcpCli.cfg.Zone,
		Instance: util.GetInstanceName(instanceName),
	}, mock.Anything).Return(mockOperation, nil)

	err := gcpCli.DeleteInstance(ctx, instanceName)
	assert.NoError(t, err)

	mockClient.AssertExpectations(t)
}

func TestDeleteInstanceNotFound(t *testing.T) {
	ctx := context.Background()
	mockClient := new(MockGcpClient)
	WaitOp = func(op *compute.Operation, ctx context.Context, opts ...gax.CallOption) error {
		return nil
	}
	gcpCli := &GcpCli{
		cfg: &config.Config{
			Zone:             "europe-west1-d",
			ProjectId:        "my-project",
			NetworkID:        "my-network",
			SubnetworkID:     "my-subnetwork",
			CredentialsFile:  "path/to/credentials.json",
			ExternalIPAccess: true,
		},
		client: mockClient,
	}

	instanceName := "garm-instance"
	mockOperation := &compute.Operation{}
	mockErr, _ := apierror.FromError(&googleapi.Error{
		Code: 404,
	})
	mockClient.On("Delete", ctx, &computepb.DeleteInstanceRequest{
		Project:  gcpCli.cfg.ProjectId,
		Zone:     gcpCli.cfg.Zone,
		Instance: util.GetInstanceName(instanceName),
	}, mock.Anything).Return(mockOperation, mockErr)

	err := gcpCli.DeleteInstance(ctx, instanceName)
	assert.NoError(t, err)

	mockClient.AssertExpectations(t)
}

func TestDeleteInstanceError(t *testing.T) {
	ctx := context.Background()
	mockClient := new(MockGcpClient)
	WaitOp = func(op *compute.Operation, ctx context.Context, opts ...gax.CallOption) error {
		return nil
	}
	gcpCli := &GcpCli{
		cfg: &config.Config{
			Zone:             "europe-west1-d",
			ProjectId:        "my-project",
			NetworkID:        "my-network",
			SubnetworkID:     "my-subnetwork",
			CredentialsFile:  "path/to/credentials.json",
			ExternalIPAccess: true,
		},
		client: mockClient,
	}

	instanceName := "garm-instance"
	mockOperation := &compute.Operation{}
	mockErr, _ := apierror.FromError(&googleapi.Error{
		Code: 403,
	})
	mockClient.On("Delete", ctx, &computepb.DeleteInstanceRequest{
		Project:  gcpCli.cfg.ProjectId,
		Zone:     gcpCli.cfg.Zone,
		Instance: util.GetInstanceName(instanceName),
	}, mock.Anything).Return(mockOperation, mockErr)

	err := gcpCli.DeleteInstance(ctx, instanceName)
	assert.Error(t, err)

	mockClient.AssertExpectations(t)
}

func TestStopInstance(t *testing.T) {
	ctx := context.Background()
	mockClient := new(MockGcpClient)
	WaitOp = func(op *compute.Operation, ctx context.Context, opts ...gax.CallOption) error {
		return nil
	}
	gcpCli := &GcpCli{
		cfg: &config.Config{
			Zone:             "europe-west1-d",
			ProjectId:        "my-project",
			NetworkID:        "my-network",
			SubnetworkID:     "my-subnetwork",
			CredentialsFile:  "path/to/credentials.json",
			ExternalIPAccess: true,
		},
		client: mockClient,
	}

	instanceName := "garm-instance"
	mockOperation := &compute.Operation{}
	mockClient.On("Stop", ctx, &computepb.StopInstanceRequest{
		Project:  gcpCli.cfg.ProjectId,
		Zone:     gcpCli.cfg.Zone,
		Instance: util.GetInstanceName(instanceName),
	}, mock.Anything).Return(mockOperation, nil)

	err := gcpCli.StopInstance(ctx, instanceName)
	assert.NoError(t, err)

	mockClient.AssertExpectations(t)
}

func TestStartInstance(t *testing.T) {
	ctx := context.Background()
	mockClient := new(MockGcpClient)
	WaitOp = func(op *compute.Operation, ctx context.Context, opts ...gax.CallOption) error {
		return nil
	}
	gcpCli := &GcpCli{
		cfg: &config.Config{
			Zone:             "europe-west1-d",
			ProjectId:        "my-project",
			NetworkID:        "my-network",
			SubnetworkID:     "my-subnetwork",
			CredentialsFile:  "path/to/credentials.json",
			ExternalIPAccess: true,
		},
		client: mockClient,
	}

	instanceName := "garm-instance"
	mockOperation := &compute.Operation{}
	mockClient.On("Start", ctx, &computepb.StartInstanceRequest{
		Project:  gcpCli.cfg.ProjectId,
		Zone:     gcpCli.cfg.Zone,
		Instance: util.GetInstanceName(instanceName),
	}, mock.Anything).Return(mockOperation, nil)

	err := gcpCli.StartInstance(ctx, instanceName)
	assert.NoError(t, err)

	mockClient.AssertExpectations(t)
}
