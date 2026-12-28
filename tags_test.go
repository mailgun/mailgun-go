package mailgun_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/mailgun/mailgun-go/v5"
	"github.com/mailgun/mailgun-go/v5/mtypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	fromUser       = "=?utf-8?q?Katie_Brewer=2C_CFP=C2=AE?= <joe@example.com>"
	exampleSubject = "Mailgun-go Example Subject"
	exampleText    = "Testing some Mailgun awesomeness!"
)

func TestTags(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	msg := mailgun.NewMessage(testDomain, fromUser, exampleSubject, exampleText, "test@example.com")
	require.NoError(t, msg.AddTag("newsletter"))
	require.NoError(t, msg.AddTag("homer"))
	require.NoError(t, msg.AddTag("bart"))
	require.NoError(t, msg.AddTag("marge"))
	require.NoError(t, msg.AddTag("lisa"))
	require.NoError(t, msg.AddTag("maggie"))
	require.NoError(t, msg.AddTag("burns"))
	require.NoError(t, msg.AddTag("milhouse"))
	require.NoError(t, msg.AddTag("moe"))
	require.NoError(t, msg.AddTag("selma"))
	require.NotNil(t, msg.AddTag("disco-steve"))
	require.NotNil(t, msg.AddTag("newsletter"))

	ctx := t.Context()
	// Create an email with some tags attached
	_, err = mg.Send(ctx, msg)
	require.NoError(t, err)

	// Wait for the tag to show up
	require.NoError(t, waitForTag(ctx, mg, "newsletter"))

	// Should return a list of available tags
	it := mg.ListTags(testDomain, nil)
	var page []mtypes.Tag
	for it.Next(ctx, &page) {
		require.True(t, len(page) != 0)
	}
	require.NoError(t, it.Err())

	// Should return a limited list of available tags
	cursor := mg.ListTags(testDomain, &mailgun.ListTagOptions{Limit: 1})

	var tags []mtypes.Tag
	for cursor.Next(ctx, &tags) {
		require.Len(t, tags, 1)
	}
	require.NoError(t, cursor.Err())

	err = mg.DeleteTag(ctx, testDomain, "newsletter")
	require.NoError(t, err)

	tag, err := mg.GetTag(ctx, testDomain, "homer")
	require.NoError(t, err)
	assert.Equal(t, "homer", tag.Value)

	_, err = mg.GetTag(ctx, testDomain, "i-dont-exist")
	require.NotNil(t, err)
	assert.Equal(t, 404, mailgun.GetStatusFromErr(err))
}

func waitForTag(ctx context.Context, mg mailgun.Mailgun, tag string) error {
	var attempts int
	for attempts <= 5 {
		_, err := mg.GetTag(ctx, testDomain, tag)
		if err != nil {
			if mailgun.GetStatusFromErr(err) == 404 {
				time.Sleep(time.Second * 2)
				attempts++
				continue
			}

			return err
		}

		return nil
	}

	return fmt.Errorf("waited too long for tag '%s' to show up", tag)
}

func TestDeleteTag(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	require.NoError(t, mg.DeleteTag(ctx, testDomain, "newsletter"))
}

func TestTagWithSpecialCharacters(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	require.NoError(t, mg.SetAPIBase(server.URL()))
	ctx := t.Context()
	msg := mailgun.NewMessage(testDomain, fromUser, exampleSubject, exampleText, "test@example.com")
	names := []string{"weekly+digest", "weekly digest"}
	require.NoError(t, msg.AddTag(names...))
	_, err := mg.Send(ctx, msg)
	require.NoError(t, err)

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			tag, err := mg.GetTag(ctx, testDomain, name)
			require.NoError(t, err)
			assert.Equal(t, name, tag.Value)

			require.NoError(t, mg.DeleteTag(ctx, testDomain, name))
			_, err = mg.GetTag(ctx, testDomain, name)
			require.Error(t, err)
			assert.Equal(t, http.StatusNotFound, mailgun.GetStatusFromErr(err))
		})
	}
}
