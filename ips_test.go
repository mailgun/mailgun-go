package mailgun_test

import (
	"testing"
	"time"

	"github.com/mailgun/mailgun-go/v5"
	"github.com/mailgun/mailgun-go/v5/mocks"
	"github.com/mailgun/mailgun-go/v5/mtypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListIPs(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()
	list, err := mg.ListIPs(ctx, false, false)
	require.NoError(t, err)
	require.Len(t, list, 3)

	ip, err := mg.GetIP(ctx, list[0].IP)
	require.NoError(t, err)

	assert.Equal(t, list[0].IP, ip.IP)
	assert.True(t, list[0].IsOnWarmup)
	assert.False(t, list[1].IsOnWarmup)
	assert.False(t, list[2].IsOnWarmup)
	assert.True(t, list[0].Dedicated)
	assert.True(t, list[1].Dedicated)
	assert.False(t, list[2].Dedicated)
	assert.Equal(t, new(true), list[0].Enabled)
	assert.Equal(t, new(false), list[1].Enabled)
	assert.Nil(t, list[2].Enabled)
	assert.Equal(t, "luna.mailgun.net", ip.RDNS)
	assert.Nil(t, ip.Enabled)
}

func TestDomainIPs(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()
	err = mg.AddDomainIP(ctx, testDomain, "192.172.1.1")
	require.NoError(t, err)

	list, err := mg.ListDomainIPs(ctx, testDomain)
	require.NoError(t, err)

	require.Len(t, list, 1)
	require.Equal(t, "192.172.1.1", list[0].IP)

	err = mg.DeleteDomainIP(ctx, testDomain, "192.172.1.1")
	require.NoError(t, err)

	list, err = mg.ListDomainIPs(ctx, testDomain)
	require.NoError(t, err)

	require.Len(t, list, 0)
}

func TestListIPDomains(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	ctx := t.Context()

	it := mg.ListIPDomains("192.172.1.1", nil)
	var page []mtypes.DomainIPs
	for it.Next(ctx, &page) {
		for _, d := range page {
			t.Logf("TestListDomains: %#v\n", d)
		}
	}
	t.Logf("TestListDomains: %d domains retrieved\n", it.TotalCount)
	require.NoError(t, it.Err())
	assert.True(t, it.TotalCount != 0)
}

func TestListIPDomainsLinkedAt(t *testing.T) {
	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(server.URL())
	require.NoError(t, err)

	it := mg.ListIPDomains("192.172.1.1", nil)
	var page []mtypes.DomainIPs
	require.True(t, it.Next(t.Context(), &page))
	require.NoError(t, it.Err())

	require.NotEmpty(t, page)
	require.NotNil(t, page[0].LinkedAt)
	assert.Equal(t, time.Date(2026, time.January, 2, 15, 4, 5, 0, time.UTC), *page[0].LinkedAt)
}

func TestListIPDomainsSearch(t *testing.T) {
	// A separate server, to not depend on the domains created by other tests.
	srv := mocks.NewServer()
	defer srv.Stop()

	mg := mailgun.NewMailgun(testKey)
	err := mg.SetAPIBase(srv.URL())
	require.NoError(t, err)

	ctx := t.Context()
	for _, name := range []string{"one.example.com", "two.example.com"} {
		_, err = mg.CreateDomain(ctx, name, nil)
		require.NoError(t, err)
	}

	it := mg.ListIPDomains("192.172.1.1", &mailgun.ListIPDomainOptions{Limit: 1, Search: "example"})

	var names []string
	var page []mtypes.DomainIPs
	for it.Next(ctx, &page) {
		for _, d := range page {
			names = append(names, d.Domain)
		}
	}
	require.NoError(t, it.Err())
	assert.Equal(t, []string{"one.example.com", "two.example.com"}, names)
	assert.Equal(t, 2, it.TotalCount)

	require.True(t, it.First(ctx, &page))
	assert.Equal(t, "one.example.com", page[0].Domain)
	require.True(t, it.Last(ctx, &page))
	assert.Equal(t, "two.example.com", page[0].Domain)
	require.True(t, it.Previous(ctx, &page))
	assert.Equal(t, "one.example.com", page[0].Domain)
}
