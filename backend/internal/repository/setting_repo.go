package repository

import (
	"context"
	"errors"
	"time"

	"github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/setting"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// SetContentModerationConfig holds live group rows until the setting is written.
// Deletion takes FOR UPDATE on the group before cleaning this setting, so both
// operations follow the same lock order: groups, then settings.
func (r *settingRepository) SetContentModerationConfig(ctx context.Context, value string, groupIDs []int64) error {
	tx, err := r.client.Tx(ctx)
	if err != nil && !errors.Is(err, ent.ErrTxStarted) {
		return err
	}
	client := r.client
	if err == nil {
		defer func() { _ = tx.Rollback() }()
		client = tx.Client()
	}
	if err := lockLiveGroups(ctx, client, groupIDs); err != nil {
		return err
	}
	now := time.Now()
	if err := client.Setting.Create().SetKey(service.SettingKeyContentModerationConfig).
		SetValue(value).SetUpdatedAt(now).OnConflictColumns(setting.FieldKey).
		UpdateNewValues().Exec(ctx); err != nil {
		return err
	}
	if tx != nil {
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	r.cache.Invalidate()
	return nil
}

type settingRepository struct {
	client *ent.Client
	cache  *needtokenSettingCache
}

func NewSettingRepository(client *ent.Client) service.SettingRepository {
	return &settingRepository{
		client: client,
		cache:  newNeedtokenSettingCacheFromEnv(),
	}
}

func (r *settingRepository) fetchAllSettings(ctx context.Context) ([]service.Setting, error) {
	rows, err := r.client.Setting.Query().All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]service.Setting, 0, len(rows))
	for _, m := range rows {
		out = append(out, service.Setting{
			ID:        m.ID,
			Key:       m.Key,
			Value:     m.Value,
			UpdatedAt: m.UpdatedAt,
		})
	}
	return out, nil
}

func (r *settingRepository) Get(ctx context.Context, key string) (*service.Setting, error) {
	if r.cache != nil {
		snap, err := r.cache.loadSnapshot(ctx, r.fetchAllSettings)
		if err != nil {
			return nil, err
		}
		item, ok := snap[key]
		if !ok {
			return nil, service.ErrSettingNotFound
		}
		cp := item
		return &cp, nil
	}
	m, err := r.client.Setting.Query().Where(setting.KeyEQ(key)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, service.ErrSettingNotFound
		}
		return nil, err
	}
	return &service.Setting{
		ID:        m.ID,
		Key:       m.Key,
		Value:     m.Value,
		UpdatedAt: m.UpdatedAt,
	}, nil
}

func (r *settingRepository) GetValue(ctx context.Context, key string) (string, error) {
	setting, err := r.Get(ctx, key)
	if err != nil {
		return "", err
	}
	return setting.Value, nil
}

func (r *settingRepository) Set(ctx context.Context, key, value string) error {
	now := time.Now()
	err := r.client.Setting.
		Create().
		SetKey(key).
		SetValue(value).
		SetUpdatedAt(now).
		OnConflictColumns(setting.FieldKey).
		UpdateNewValues().
		Exec(ctx)
	if err == nil {
		r.cache.Invalidate()
	}
	return err
}

// ReplaceExistingAdminAPIKey 原子轮换仍存在的旧版管理员密钥。
// 受影响行数为零表示密钥已被删除或不存在，绝不能通过 upsert 重新创建。
func (r *settingRepository) ReplaceExistingAdminAPIKey(ctx context.Context, value string) (bool, error) {
	n, err := r.client.Setting.Update().
		Where(setting.KeyEQ(service.SettingKeyAdminAPIKey), setting.ValueNEQ("")).
		SetValue(value).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return false, err
	}
	if n == 1 {
		r.cache.Invalidate()
	}
	return n == 1, nil
}

func (r *settingRepository) GetMultiple(ctx context.Context, keys []string) (map[string]string, error) {
	if len(keys) == 0 {
		return map[string]string{}, nil
	}
	if r.cache != nil {
		snap, err := r.cache.loadSnapshot(ctx, r.fetchAllSettings)
		if err != nil {
			return nil, err
		}
		result := make(map[string]string, len(keys))
		for _, k := range keys {
			if item, ok := snap[k]; ok {
				result[k] = item.Value
			}
		}
		return result, nil
	}
	settings, err := r.client.Setting.Query().Where(setting.KeyIn(keys...)).All(ctx)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string)
	for _, s := range settings {
		result[s.Key] = s.Value
	}
	return result, nil
}

func (r *settingRepository) SetMultiple(ctx context.Context, settings map[string]string) error {
	if len(settings) == 0 {
		return nil
	}

	now := time.Now()
	builders := make([]*ent.SettingCreate, 0, len(settings))
	for key, value := range settings {
		builders = append(builders, r.client.Setting.Create().SetKey(key).SetValue(value).SetUpdatedAt(now))
	}
	err := r.client.Setting.
		CreateBulk(builders...).
		OnConflictColumns(setting.FieldKey).
		UpdateNewValues().
		Exec(ctx)
	if err == nil {
		r.cache.Invalidate()
	}
	return err
}

func (r *settingRepository) GetAll(ctx context.Context) (map[string]string, error) {
	if r.cache != nil {
		snap, err := r.cache.loadSnapshot(ctx, r.fetchAllSettings)
		if err != nil {
			return nil, err
		}
		result := make(map[string]string, len(snap))
		for k, s := range snap {
			result[k] = s.Value
		}
		return result, nil
	}
	settings, err := r.client.Setting.Query().All(ctx)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string)
	for _, s := range settings {
		result[s.Key] = s.Value
	}
	return result, nil
}

func (r *settingRepository) Delete(ctx context.Context, key string) error {
	_, err := r.client.Setting.Delete().Where(setting.KeyEQ(key)).Exec(ctx)
	if err == nil {
		r.cache.Invalidate()
	}
	return err
}
