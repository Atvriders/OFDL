package data

import (
	"errors"

	"github.com/ofdl/ofdl/model"
	"github.com/ofdl/ofdl/model/query"
	"github.com/ofdl/ofdl/ofdl/onlyfans"
	"gorm.io/gorm"
)

type GormOFDLData struct {
	DB    *gorm.DB
	Query *query.Query
}

var _ OFDLDataAPI = &GormOFDLData{}

func (o *GormOFDLData) GetSubscriptions() ([]*model.Subscription, error) {
	return o.Query.Subscription.Find()
}

func (o *GormOFDLData) GetEnabledSubscriptions() ([]*model.Subscription, error) {
	return o.Query.Subscription.GetEnabled()
}

func (o *GormOFDLData) SaveSubscription(v onlyfans.Subscription) error {
	var sub model.Subscription
	if err := o.DB.First(&sub, uint(v.ID)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			sub = model.Subscription{
				Model: gorm.Model{
					ID: uint(v.ID),
				},
			}
		} else {
			return err
		}
	}

	sub.Avatar = v.Avatar
	sub.Header = v.Header
	sub.Name = v.Name
	sub.Username = v.Username

	if err := o.DB.Save(&sub).Error; err != nil {
		return err
	}

	return nil
}

func (o *GormOFDLData) SaveMediaPost(v onlyfans.MediaPost) error {
	var mp model.Post
	if err := o.DB.First(&mp, uint(v.ID)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			mp = model.Post{
				Model: gorm.Model{
					ID: uint(v.ID),
				},
			}
		} else {
			return err
		}
	}

	mp.SubscriptionID = uint(v.Author.ID)
	mp.Text = v.Text
	mp.PostedAt = v.PostedAt

	// only saves during a create operation
	for _, m := range v.Media {
		mp.Medias = append(mp.Medias, model.Media{
			Model: gorm.Model{
				ID: uint(m.ID),
			},
			Type: m.Type,
			Full: m.Full,
		})
	}

	return o.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&mp).Error; err != nil {
			return err
		}
		for _, m := range v.Media {
			if err := refreshLink(tx, &model.Media{}, m.ID, "full", m.Full); err != nil {
				return err
			}
		}
		return nil
	})
}

func (o *GormOFDLData) SaveMessage(id uint, v onlyfans.Message) error {
	var msg model.Message
	if err := o.DB.First(&msg, uint(v.ID)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			msg = model.Message{
				Model: gorm.Model{
					ID: uint(v.ID),
				},
			}
		} else {
			return err
		}
	}

	msg.SubscriptionID = id
	msg.Text = v.Text
	msg.PostedAt = v.CreatedAt

	for _, m := range v.Media {
		if !m.CanView {
			continue
		}

		mm := model.MessageMedia{
			Model: gorm.Model{
				ID: uint(m.ID),
			},
			Type: m.Type,
		}

		if m.Src != nil {
			mm.Src = *m.Src
		}

		msg.Medias = append(msg.Medias, mm)
	}

	return o.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&msg).Error; err != nil {
			return err
		}
		for _, mm := range msg.Medias {
			if err := refreshLink(tx, &model.MessageMedia{}, int(mm.ID), "src", mm.Src); err != nil {
				return err
			}
		}
		return nil
	})
}

// refreshLink updates the link of media that is still to be downloaded. Links
// expire, and saving a post or message leaves its existing media rows alone.
func refreshLink(tx *gorm.DB, media interface{}, id int, column, url string) error {
	if url == "" {
		return nil
	}
	return tx.Model(media).
		Where("id = ? AND downloaded_at IS NULL", id).
		Update(column, url).Error
}

// HasQueuedMedia reports whether a subscription has post media that is still to
// be downloaded.
func (o *GormOFDLData) HasQueuedMedia(subscriptionID uint) (bool, error) {
	var n int64
	err := o.DB.Model(&model.Media{}).
		Joins("JOIN posts ON posts.id = media.post_id").
		Where("posts.subscription_id = ? AND media.downloaded_at IS NULL", subscriptionID).
		Count(&n).Error
	return n > 0, err
}
