package ofdl

import (
	"github.com/ofdl/ofdl/model"
)

// GetMissingMedia returns up to limit media from posts of these users that are
// still to be downloaded.
func (o *OFDL) GetMissingMedia(users []*model.Subscription, limit int) ([]model.DownloadableMedia, error) {
	q, p := o.Query.Media, o.Query.Post
	posts := p.Select(p.ID).Where(p.SubscriptionID.In(ids(users)...))
	return ToDownloadableMedia(
		q.Preload(
			q.Post,
			q.Post.Subscription,
		).Where(
			q.DownloadedAt.IsNull(),
			q.Columns(q.PostID).In(posts),
		).Limit(limit).Find(),
	)
}

// GetMissingMessageMedia returns up to limit media from messages of these users
// that are still to be downloaded.
func (o *OFDL) GetMissingMessageMedia(users []*model.Subscription, limit int) ([]model.DownloadableMedia, error) {
	q, m := o.Query.MessageMedia, o.Query.Message
	messages := m.Select(m.ID).Where(m.SubscriptionID.In(ids(users)...))
	return ToDownloadableMedia(
		q.Preload(
			q.Message,
			q.Message.Subscription,
		).Where(
			q.DownloadedAt.IsNull(),
			q.Columns(q.MessageID).In(messages),
		).Limit(limit).Find(),
	)
}

func ids(users []*model.Subscription) []uint {
	r := make([]uint, len(users))
	for i, u := range users {
		r[i] = u.ID
	}
	return r
}

func ToDownloadableMedia[T model.DownloadableMedia](v []T, e error) ([]model.DownloadableMedia, error) {
	r := make([]model.DownloadableMedia, len(v))
	for i := range v {
		r[i] = v[i]
	}
	return r, e
}
