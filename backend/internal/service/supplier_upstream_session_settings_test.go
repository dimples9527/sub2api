package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type supplierUpstreamSessionSettingRepoStub struct {
	threshold int
	err       error
}

func (s *supplierUpstreamSessionSettingRepoStub) GetAlertThreshold(context.Context) (int, error) {
	if s.err != nil {
		return 0, s.err
	}
	return s.threshold, nil
}

func (s *supplierUpstreamSessionSettingRepoStub) SetAlertThreshold(_ context.Context, threshold int) error {
	if s.err != nil {
		return s.err
	}
	s.threshold = threshold
	return nil
}

func TestSupplierUpstreamSessionAlertThreshold_DefaultsAndFallback(t *testing.T) {
	svc := NewSupplierUpstreamSessionSettingsService(&supplierUpstreamSessionSettingRepoStub{threshold: 0})
	require.Equal(t, DefaultSupplierUpstreamSessionAlertThreshold, svc.SupplierUpstreamSessionAlertThreshold(context.Background()))

	settings, err := svc.GetSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, DefaultSupplierUpstreamSessionAlertThreshold, settings.Threshold)

	failing := NewSupplierUpstreamSessionSettingsService(&supplierUpstreamSessionSettingRepoStub{err: errors.New("boom")})
	require.Equal(t, DefaultSupplierUpstreamSessionAlertThreshold, failing.SupplierUpstreamSessionAlertThreshold(context.Background()))
}

func TestSupplierUpstreamSessionAlertThreshold_UpdateValidation(t *testing.T) {
	repo := &supplierUpstreamSessionSettingRepoStub{threshold: DefaultSupplierUpstreamSessionAlertThreshold}
	svc := NewSupplierUpstreamSessionSettingsService(repo)

	updated, err := svc.UpdateSettings(context.Background(), 8)
	require.NoError(t, err)
	require.Equal(t, 8, updated.Threshold)
	require.Equal(t, 8, repo.threshold)

	_, err = svc.UpdateSettings(context.Background(), 0)
	require.Error(t, err)
	_, err = svc.UpdateSettings(context.Background(), 1001)
	require.Error(t, err)
}
