package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-fuego/fuego"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHQOnlyRecordings(t *testing.T) {
	dir := t.TempDir()
	repo, err := NewRepoOperation(filepath.Join(dir, "test.db"))
	require.NoError(t, err)
	defer func() { assert.NoError(t, repo.db.Close()) }()
	ctx := t.Context()

	for _, op := range []*Operation{
		{WorldName: "altis", MissionName: "Open op", Filename: "open_op", Date: "2026-01-15", StorageFormat: "json", ConversionStatus: "completed"},
		{WorldName: "altis", MissionName: "HQ op", Filename: "hq_op", Date: "2026-01-16", StorageFormat: "json", ConversionStatus: "completed"},
	} {
		require.NoError(t, repo.Store(ctx, op))
	}
	hq, err := repo.GetByFilename(ctx, "hq_op")
	require.NoError(t, err)
	assert.False(t, hq.HQOnly)
	require.NoError(t, repo.SetHQOnly(ctx, hq.ID, true))
	hq, err = repo.GetByFilename(ctx, "hq_op")
	require.NoError(t, err)
	assert.True(t, hq.HQOnly)

	dataDir := filepath.Join(dir, "data")
	require.NoError(t, os.MkdirAll(dataDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dataDir, "hq_op.json.gz"), []byte("{}"), 0o644))

	jwtm := NewJWTManager("test-secret", time.Hour)
	hdlr := Handler{
		repoOperation: repo,
		setting:       Setting{Data: dataDir, Auth: Auth{Mode: "password"}},
		jwt:           jwtm,
	}
	adminToken, err := jwtm.Create("admin", WithRole("admin"))
	require.NoError(t, err)
	viewerToken, err := jwtm.Create("viewer", WithRole("viewer"))
	require.NoError(t, err)

	list := func(token string) []Operation {
		mockCtx := fuego.NewMockContext[any](nil, Filter{})
		req := httptest.NewRequest(http.MethodGet, "/api/v1/operations", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		mockCtx.SetRequest(req)
		ops, err := hdlr.GetOperations(mockCtx)
		require.NoError(t, err)
		return ops
	}
	assert.Len(t, list(viewerToken), 1)
	assert.Equal(t, "Open op", list(viewerToken)[0].MissionName)
	assert.Len(t, list(adminToken), 2)

	get := func(token string) error {
		mockCtx := fuego.NewMockContextNoBody()
		mockCtx.PathParams = map[string]string{"id": "hq_op"}
		req := httptest.NewRequest(http.MethodGet, "/api/v1/operations/hq_op", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		mockCtx.SetRequest(req)
		_, err := hdlr.GetOperation(mockCtx)
		return err
	}
	assert.Error(t, get(viewerToken))
	assert.NoError(t, get(adminToken))

	data := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/data/hq_op.json.gz", nil)
		req.SetPathValue("path", "hq_op.json.gz")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		hdlr.GetData(rec, req)
		return rec
	}
	assert.Equal(t, http.StatusNotFound, data(viewerToken).Code)
	adminRec := data(adminToken)
	assert.Equal(t, http.StatusOK, adminRec.Code)
	assert.Contains(t, adminRec.Header().Get("Cache-Control"), "private")
}
