package instance_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/massdriver-cloud/mass/internal/commands/instance"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/gql/gqltest"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Mock implementations
type MockFileSystem struct {
	mock.Mock
	CreatedDirs  []string
	WrittenFiles map[string][]byte
}

func (mfs *MockFileSystem) MkdirAll(path string, perm os.FileMode) error {
	args := mfs.Called(path, perm)
	mfs.CreatedDirs = append(mfs.CreatedDirs, path)
	return args.Error(0)
}

func (mfs *MockFileSystem) WriteFile(filename string, data []byte, perm os.FileMode) error {
	args := mfs.Called(filename, data, perm)
	if mfs.WrittenFiles == nil {
		mfs.WrittenFiles = make(map[string][]byte)
	}
	mfs.WrittenFiles[filename] = data
	return args.Error(0)
}

type MockBundleFetcher struct {
	mock.Mock
	FetchedBundles []string
}

func (mbf *MockBundleFetcher) FetchBundle(ctx context.Context, bundleName, version, directory string) error {
	args := mbf.Called(ctx, bundleName, version, directory)
	mbf.FetchedBundles = append(mbf.FetchedBundles, bundleName)
	return args.Error(0)
}

type MockResourceLister struct {
	mock.Mock
}

func (mrl *MockResourceLister) ListInstanceResources(ctx context.Context, instanceID string) ([]types.Resource, error) {
	args := mrl.Called(ctx, instanceID)
	resources, _ := args.Get(0).([]types.Resource)
	return resources, args.Error(1)
}

type MockResourceExporter struct {
	mock.Mock
	ExportedResources []string
}

func (mre *MockResourceExporter) ExportResource(ctx context.Context, resourceID, format string) (string, error) {
	args := mre.Called(ctx, resourceID, format)
	mre.ExportedResources = append(mre.ExportedResources, resourceID)
	return args.String(0), args.Error(1)
}

type MockStateFetcher struct {
	mock.Mock
	FetchedStates []string
}

func (msf *MockStateFetcher) FetchState(ctx context.Context, stateURL string) (any, error) {
	args := msf.Called(ctx, stateURL)
	msf.FetchedStates = append(msf.FetchedStates, stateURL)
	return args.Get(0), args.Error(1)
}

type stubAppliedVersionReader struct {
	version string
	err     error
}

func (s stubAppliedVersionReader) LastAppliedVersion(_ context.Context, _ string) (string, error) {
	return s.version, s.err
}

func TestExportInstance(t *testing.T) {
	tests := []struct {
		name          string
		instance      *types.Instance
		directory     string
		setupMocks    func(*MockFileSystem, *MockBundleFetcher, *MockResourceLister, *MockResourceExporter, *MockStateFetcher)
		expectedDirs  []string
		expectedFiles []string
		wantErr       bool
	}{
		{
			name: "export provisioned instance with all components",
			instance: &types.Instance{
				ID:              "ecomm-prod-db",
				Status:          "PROVISIONED",
				DeployedVersion: "1.2.3",
				Params: map[string]any{
					"param1": "value1",
					"param2": 42,
				},
				Bundle:    &types.Bundle{Name: "test-bundle"},
				Component: &types.Component{ID: "db", Name: "Database"},
				StatePaths: []types.InstanceStatePath{
					{StepName: "src", StateURL: "https://api.example.com/state/ecomm-prod-db/src"},
				},
			},
			directory: "/tmp/export",
			setupMocks: func(mfs *MockFileSystem, mbf *MockBundleFetcher, mrl *MockResourceLister, mre *MockResourceExporter, msf *MockStateFetcher) {
				mfs.On("MkdirAll", "/tmp/export", os.FileMode(0755)).Return(nil)
				mfs.On("WriteFile", "/tmp/export/params.json", mock.Anything, os.FileMode(0644)).Return(nil)

				mbf.On("FetchBundle", mock.Anything, "test-bundle", "1.2.3", "/tmp/export").Return(nil)

				mrl.On("ListInstanceResources", mock.Anything, "ecomm-prod-db").Return([]types.Resource{
					{ID: "resource-1", Name: "test-resource", Field: "output"},
				}, nil)
				mre.On("ExportResource", mock.Anything, "resource-1", "json").Return(`{"data": "test"}`, nil)
				mfs.On("WriteFile", "/tmp/export/artifact_output.json", mock.Anything, os.FileMode(0644)).Return(nil)

				msf.On("FetchState", mock.Anything, "https://api.example.com/state/ecomm-prod-db/src").Return(map[string]any{"version": "1.0"}, nil)
				mfs.On("WriteFile", "/tmp/export/src.tfstate.json", mock.Anything, os.FileMode(0644)).Return(nil)
			},
			expectedDirs: []string{"/tmp/export"},
			expectedFiles: []string{
				"/tmp/export/params.json",
				"/tmp/export/artifact_output.json",
				"/tmp/export/src.tfstate.json",
			},
			wantErr: false,
		},
		{
			name: "skip state write when no state exists yet",
			instance: &types.Instance{
				ID:              "ecomm-prod-cache",
				Status:          "PROVISIONED",
				DeployedVersion: "0.1.0",
				Params: map[string]any{
					"param1": "value1",
				},
				Bundle:    &types.Bundle{Name: "cache-bundle"},
				Component: &types.Component{ID: "cache"},
				StatePaths: []types.InstanceStatePath{
					{StepName: "src", StateURL: "https://api.example.com/state/ecomm-prod-cache/src"},
				},
			},
			directory: "/tmp/export",
			setupMocks: func(mfs *MockFileSystem, mbf *MockBundleFetcher, mrl *MockResourceLister, mre *MockResourceExporter, msf *MockStateFetcher) {
				mfs.On("MkdirAll", "/tmp/export", os.FileMode(0755)).Return(nil)
				mfs.On("WriteFile", "/tmp/export/params.json", mock.Anything, os.FileMode(0644)).Return(nil)

				mbf.On("FetchBundle", mock.Anything, "cache-bundle", "0.1.0", "/tmp/export").Return(nil)

				mrl.On("ListInstanceResources", mock.Anything, "ecomm-prod-cache").Return([]types.Resource{}, nil)

				msf.On("FetchState", mock.Anything, "https://api.example.com/state/ecomm-prod-cache/src").Return(nil, instance.ErrNoState)
			},
			expectedDirs: []string{"/tmp/export"},
			expectedFiles: []string{
				"/tmp/export/params.json",
			},
			wantErr: false,
		},
		{
			name: "skip export for non-provisioned instance",
			instance: &types.Instance{
				ID:        "ecomm-prod-pending",
				Status:    "INITIALIZED",
				Bundle:    &types.Bundle{Name: "pending-bundle"},
				Component: &types.Component{ID: "pending"},
			},
			directory: "/tmp/export",
			setupMocks: func(mfs *MockFileSystem, mbf *MockBundleFetcher, mrl *MockResourceLister, mre *MockResourceExporter, msf *MockStateFetcher) {
			},
			expectedDirs:  []string{},
			expectedFiles: []string{},
			wantErr:       false,
		},
		{
			name:      "validation error for invalid instance",
			instance:  &types.Instance{ID: "invalid-instance"},
			directory: "/tmp/export",
			setupMocks: func(mfs *MockFileSystem, mbf *MockBundleFetcher, mrl *MockResourceLister, mre *MockResourceExporter, msf *MockStateFetcher) {
			},
			expectedDirs:  []string{},
			expectedFiles: []string{},
			wantErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockFS := &MockFileSystem{}
			mockBundleFetcher := &MockBundleFetcher{}
			mockResourceLister := &MockResourceLister{}
			mockResourceExporter := &MockResourceExporter{}
			mockStateFetcher := &MockStateFetcher{}

			tt.setupMocks(mockFS, mockBundleFetcher, mockResourceLister, mockResourceExporter, mockStateFetcher)

			config := instance.ExportInstanceConfig{
				FileSystem:           mockFS,
				BundleFetcher:        mockBundleFetcher,
				ResourceLister:       mockResourceLister,
				ResourceExporter:     mockResourceExporter,
				StateFetcher:         mockStateFetcher,
				AppliedVersionReader: stubAppliedVersionReader{},
			}

			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()

			err := instance.ExportInstanceWithConfig(ctx, &config, tt.instance, tt.directory)

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			mockFS.AssertExpectations(t)
			mockBundleFetcher.AssertExpectations(t)
			mockResourceLister.AssertExpectations(t)
			mockResourceExporter.AssertExpectations(t)
			mockStateFetcher.AssertExpectations(t)

			assert.ElementsMatch(t, tt.expectedDirs, mockFS.CreatedDirs)

			for _, expectedFile := range tt.expectedFiles {
				_, exists := mockFS.WrittenFiles[expectedFile]
				assert.True(t, exists, "Expected file %s to be written", expectedFile)
			}
		})
	}
}

func TestExportInstance_FileSystemError(t *testing.T) {
	inst := &types.Instance{
		ID:              "ecomm-prod-db",
		Status:          "PROVISIONED",
		DeployedVersion: "1.2.3",
		Bundle:          &types.Bundle{Name: "test-bundle"},
		Component:       &types.Component{ID: "db"},
	}

	mockFS := &MockFileSystem{}
	mockFS.On("MkdirAll", mock.Anything, mock.Anything).Return(os.ErrPermission)

	config := instance.ExportInstanceConfig{
		FileSystem:           mockFS,
		BundleFetcher:        &MockBundleFetcher{},
		ResourceLister:       &MockResourceLister{},
		ResourceExporter:     &MockResourceExporter{},
		StateFetcher:         &MockStateFetcher{},
		AppliedVersionReader: stubAppliedVersionReader{},
	}

	ctx := t.Context()
	err := instance.ExportInstanceWithConfig(ctx, &config, inst, "/tmp/export")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create directory")
}

func TestExportInstance_BundleVersion(t *testing.T) {
	tests := []struct {
		name        string
		reader      stubAppliedVersionReader
		wantVersion string
	}{
		{name: "uses the last applied version", reader: stubAppliedVersionReader{version: "2.0.0"}, wantVersion: "2.0.0"},
		{name: "falls back to the deployed version", reader: stubAppliedVersionReader{}, wantVersion: "1.0.0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inst := &types.Instance{
				ID:              "ecomm-prod-db",
				Status:          "PROVISIONED",
				DeployedVersion: "1.0.0",
				Bundle:          &types.Bundle{Name: "aws-rds-postgres"},
				Component:       &types.Component{ID: "db"},
			}

			mockFS := &MockFileSystem{}
			mockFS.On("MkdirAll", "/tmp/export", os.FileMode(0755)).Return(nil)
			mockBundleFetcher := &MockBundleFetcher{}
			mockBundleFetcher.On("FetchBundle", mock.Anything, "aws-rds-postgres", tt.wantVersion, "/tmp/export").Return(nil)
			mockResourceLister := &MockResourceLister{}
			mockResourceLister.On("ListInstanceResources", mock.Anything, "ecomm-prod-db").Return([]types.Resource{}, nil)

			config := instance.ExportInstanceConfig{
				FileSystem:           mockFS,
				BundleFetcher:        mockBundleFetcher,
				ResourceLister:       mockResourceLister,
				ResourceExporter:     &MockResourceExporter{},
				StateFetcher:         &MockStateFetcher{},
				AppliedVersionReader: tt.reader,
			}

			err := instance.ExportInstanceWithConfig(t.Context(), &config, inst, "/tmp/export")

			require.NoError(t, err)
			mockBundleFetcher.AssertExpectations(t)
		})
	}
}

func TestExportInstance_AppliedVersionError(t *testing.T) {
	inst := &types.Instance{
		ID:              "ecomm-prod-db",
		Status:          "PROVISIONED",
		DeployedVersion: "1.0.0",
		Bundle:          &types.Bundle{Name: "aws-rds-postgres"},
		Component:       &types.Component{ID: "db"},
	}

	config := instance.ExportInstanceConfig{
		FileSystem:           &MockFileSystem{},
		BundleFetcher:        &MockBundleFetcher{},
		ResourceLister:       &MockResourceLister{},
		ResourceExporter:     &MockResourceExporter{},
		StateFetcher:         &MockStateFetcher{},
		AppliedVersionReader: stubAppliedVersionReader{err: errors.New("connection refused")},
	}

	err := instance.ExportInstanceWithConfig(t.Context(), &config, inst, "/tmp/export")

	require.ErrorContains(t, err, "connection refused")
}

func TestDefaultAppliedVersionReader(t *testing.T) {
	tests := []struct {
		name     string
		response gqltest.Response
		want     string
	}{
		{
			name:     "returns the last applied version",
			response: gqltest.RespondWithData(map[string]any{"instance": map[string]any{"lastAppliedVersion": "2.0.0"}}),
			want:     "2.0.0",
		},
		{
			name:     "returns empty when the version is null",
			response: gqltest.RespondWithData(map[string]any{"instance": map[string]any{"lastAppliedVersion": nil}}),
			want:     "",
		},
		{
			name:     "returns empty when the server does not have the field",
			response: gqltest.RespondWithError(`Cannot query field "lastAppliedVersion" on type "Instance".`),
			want:     "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := gqltest.NewClient(tt.response)
			reader := &instance.DefaultAppliedVersionReader{Client: client, OrganizationID: "acme"}

			got, err := reader.LastAppliedVersion(t.Context(), "ecomm-prod-db")

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			reqs := client.Requests()
			require.Len(t, reqs, 1)
			assert.Equal(t, map[string]any{"organizationId": "acme", "id": "ecomm-prod-db"}, reqs[0].Variables)
		})
	}
}

func TestDefaultAppliedVersionReader_OtherErrors(t *testing.T) {
	client := gqltest.NewClient(gqltest.RespondWithError(`Instance not found`))
	reader := &instance.DefaultAppliedVersionReader{Client: client, OrganizationID: "acme"}

	_, err := reader.LastAppliedVersion(t.Context(), "ecomm-prod-db")

	require.ErrorContains(t, err, "Instance not found")
}

func TestDefaultStateFetcherUsesBasicAuth(t *testing.T) {
	const orgID = "acme"

	tests := []struct {
		name   string
		apiKey string
	}{
		{name: "personal access token", apiKey: "mds_testtoken"},
		{name: "legacy api key", apiKey: "legacykey"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			t.Setenv("MASSDRIVER_PROFILE", "")

			var gotUser, gotPass string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var ok bool
				gotUser, gotPass, ok = r.BasicAuth()
				if !ok {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				_, _ = w.Write([]byte(`{"version":4,"serial":1}`))
			}))
			defer srv.Close()

			client, err := massdriver.NewClient(
				massdriver.WithAPIKey(tc.apiKey),
				massdriver.WithOrganizationID(orgID),
				massdriver.WithBaseURL(srv.URL),
			)
			require.NoError(t, err)

			fetcher := &instance.DefaultStateFetcher{Client: client}
			state, err := fetcher.FetchState(t.Context(), srv.URL+"/state/proj-env-inst/src")
			require.NoError(t, err)

			assert.Equal(t, orgID, gotUser)
			assert.Equal(t, tc.apiKey, gotPass)
			assert.Equal(t, map[string]any{"version": float64(4), "serial": float64(1)}, state)
		})
	}
}

func TestChildDir(t *testing.T) {
	tests := []struct {
		name     string
		parentID string
		id       string
		want     string
		wantErr  bool
	}{
		{name: "instance under environment", parentID: "web-prod", id: "web-prod-app", want: "app"},
		{name: "environment under project", parentID: "web", id: "web-prod", want: "prod"},
		{name: "parent ID is a prefix of another segment", parentID: "web-prod", id: "web-production-app", wantErr: true},
		{name: "different parent", parentID: "web-prod", id: "api-prod-app", wantErr: true},
		{name: "nothing after the parent", parentID: "web-prod", id: "web-prod-", wantErr: true},
		{name: "same as the parent", parentID: "web-prod", id: "web-prod", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := instance.ChildDir(tt.parentID, tt.id)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %t", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
