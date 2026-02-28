package store

import (
	"context"
	"encoding/json"

	"github.com/pkg/errors"

	aiplugin "github.com/usememos/memos/plugin/ai"
)

// InstanceSettingKeyAI is the key for AI settings.
// Matches the proto enum value AI = 5. Once `buf generate` is run,
// this can be replaced with storepb.InstanceSettingKey_AI.
const InstanceSettingKeyAI = "AI"

// GetInstanceAISetting retrieves the AI setting from the store.
func (s *Store) GetInstanceAISetting(ctx context.Context) (*aiplugin.InstanceAISetting, error) {
	aiSetting := &aiplugin.InstanceAISetting{
		MaxContextMemos: 5, // default
	}

	list, err := s.driver.ListInstanceSettings(ctx, &FindInstanceSetting{
		Name: InstanceSettingKeyAI,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to list instance settings for AI")
	}
	if len(list) > 0 && list[0].Value != "" {
		if err := json.Unmarshal([]byte(list[0].Value), aiSetting); err != nil {
			return nil, errors.Wrap(err, "failed to unmarshal AI setting")
		}
	}

	if aiSetting.MaxContextMemos <= 0 {
		aiSetting.MaxContextMemos = 5
	}
	return aiSetting, nil
}

// UpsertInstanceAISetting saves the AI setting to the store.
func (s *Store) UpsertInstanceAISetting(ctx context.Context, setting *aiplugin.InstanceAISetting) error {
	valueBytes, err := json.Marshal(setting)
	if err != nil {
		return errors.Wrap(err, "failed to marshal AI setting")
	}
	_, err = s.driver.UpsertInstanceSetting(ctx, &InstanceSetting{
		Name:  InstanceSettingKeyAI,
		Value: string(valueBytes),
	})
	if err != nil {
		return errors.Wrap(err, "failed to upsert AI setting")
	}
	return nil
}
