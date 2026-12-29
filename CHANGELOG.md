# Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## Changes
### [5.23.4] - 2026-12-29
#### Changed
* fix: escape login path parameter in credential URLs by @pcbeingused33 in https://github.com/mailgun/mailgun-go/pull/595
* fix(tags): use the documented tag endpoint in GetTag and DeleteTag by @pcbeingused33 in https://github.com/mailgun/mailgun-go/pull/596


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.23.3...v5.23.4

### [5.23.3] - 2026-12-28
#### Changed
* fix(credentials): add mailbox, size_bytes, is_disabled, and disabled_reason to Credential by @pcbeingused33 in https://github.com/mailgun/mailgun-go/pull/593
* feat(domains): add webhooks_redact_pii and disabled fields by @pcbeingused33 in https://github.com/mailgun/mailgun-go/pull/594


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.23.2...v5.23.3

### [5.23.2] - 2026-12-27
#### Changed
* better field docs for IPAddress by @vtopc in https://github.com/mailgun/mailgun-go/pull/588
* bump golangci-lint by @vtopc in https://github.com/mailgun/mailgun-go/pull/589
* fix: Recipient.UnmarshalText panics on an empty string by @dchaudhari7177 in https://github.com/mailgun/mailgun-go/pull/592
* fix(messages): send only the file name of an attachment on Windows by @dchaudhari7177 in https://github.com/mailgun/mailgun-go/pull/591
* fix(exports): don't change the shared HTTP client in GetExportLink by @dchaudhari7177 in https://github.com/mailgun/mailgun-go/pull/590

**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.23.1...v5.23.2

### [5.23.1] - 2026-12-26
#### Changed
* fix(mocks): answer subaccount calls like the API by @DaniilPak in https://github.com/mailgun/mailgun-go/pull/582
* fix(ips): fill Dedicated and Enabled in ListIPs, add LinkedAt and Search to ListIPDomains by @pcbeingused33 in https://github.com/mailgun/mailgun-go/pull/584
* fix(domains): add SpamActionBlock and DomainStateDisabled by @pcbeingused33 in https://github.com/mailgun/mailgun-go/pull/583

**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.23.0...v5.23.1

### [5.23.0] - 2026-12-24
#### Changed
* fix(subaccounts): Small BREAKING CHANGE: send Skip, SortArray, and Enabled in ListSubaccounts by @pcbeingused33 in https://github.com/mailgun/mailgun-go/pull/577
    * BREAKING CHANGE: `ListSubaccountsOptions.Enabled` is now `*bool` instead of a value. But otherwise it was impossible to show only disabled subaccounts.


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.22.8...v5.23.0

### [5.22.8] - 2026-12-23
#### Changed
* fix(templates): keep caller's fields in UpdateTemplateVersion by @pcbeingused33 in https://github.com/mailgun/mailgun-go/pull/576
* fix: validate scheme and host in SetAPIBase and trim trailing slashes by @RamiNoodle733 in https://github.com/mailgun/mailgun-go/pull/578
* chore: use new() by @vtopc in https://github.com/mailgun/mailgun-go/pull/579

**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.22.7...v5.22.8

### [5.22.7] - 2026-12-22
#### Changed
* fix(events): do not panic on nil options in PollEvents by @pcbeingused33 in https://github.com/mailgun/mailgun-go/pull/536

**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.22.6...v5.22.7

### [5.22.6] - 2026-12-21
#### Changed
* fix: propagate template variable serialization errors before sending by @emailshelp in https://github.com/mailgun/mailgun-go/pull/569
* Bump peter-evans/create-pull-request from 8.1.3 to 8.1.4 in the github-actions group by @dependabot[bot] in https://github.com/mailgun/mailgun-go/pull/572

**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.22.5...v5.22.6

### [5.22.5] - 2026-12-19
#### Changed
* mocks: fix credential delete and subaccount enable/disable by @jackpenna7-lab in https://github.com/mailgun/mailgun-go/pull/566
* Switch tests to t.Context() by @vtopc in https://github.com/mailgun/mailgun-go/pull/568
* UpdateTemplate: always send description and keep caller's fields by @jackpenna7-lab in https://github.com/mailgun/mailgun-go/pull/567
* UpdateTemplate() and AddTemplateVersion() could panic if passing empty "template" by @vtopc in https://github.com/mailgun/mailgun-go/pull/570

**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.22.4...v5.22.5

### [5.22.4] - 2026-12-12
#### Changed
* Invalid RateLimitedError.ResetAt (X-RateLimit-Reset header) by @vtopc in https://github.com/mailgun/mailgun-go/pull/563


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.22.3...v5.22.4

### [5.22.3] - 2026-12-12
#### Changed
* GetDomainResponse has a top-level UseAutomaticSenderSecurity that the API response doesn't have (VerifyDomain and VerifyAndReturnDomain) by @vtopc in https://github.com/mailgun/mailgun-go/pull/561
* Fix alerts endpoints by @vtopc in https://github.com/mailgun/mailgun-go/pull/562


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.22.2...v5.22.3

### [5.22.2] - 2026-12-11
#### Changed
* GetDomainResponse has a top-level UseAutomaticSenderSecurity that the API response don't have (GetDomain) by @vtopc in https://github.com/mailgun/mailgun-go/pull/559


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.22.1...v5.22.2

### [5.22.1] - 2026-12-11
#### Changed
* GetDomainResponse has a top-level UseAutomaticSenderSecurity that the API response doesn't have by @vtopc in https://github.com/mailgun/mailgun-go/pull/557


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.22.0...v5.22.1

### [5.22.0] - 2026-12-10
#### Changed
* Refactor HTTP client: pass X-Mailgun-On-Behalf-Of header to all calls by @vtopc in https://github.com/mailgun/mailgun-go/pull/554


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.21.1...v5.22.0

### [5.21.1] - 2026-12-10
#### Changed
* fix(ips): do not panic in ListIPs when an IP has no details entry by @fchatterji in https://github.com/mailgun/mailgun-go/pull/553
* fix(domain_keys): accept nil options in CreateDomainKey by @fchatterji in https://github.com/mailgun/mailgun-go/pull/552

**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.21.0...v5.21.1

### [5.21.0] - 2026-12-08
#### Changed
* bump to go1.26 by @vtopc in https://github.com/mailgun/mailgun-go/pull/534
* migrate to oapi-codegen@v2.9.0 by @vtopc in https://github.com/mailgun/mailgun-go/pull/533


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.20.1...v5.21.0

### [5.20.1] - 2026-12-08
#### Changed
* Bump peter-evans/create-pull-request from 8.1.1 to 8.1.2 in the github-actions group by @dependabot[bot] in https://github.com/mailgun/mailgun-go/pull/518
* Bump peter-evans/create-pull-request from 8.1.2 to 8.1.3 in the github-actions group by @dependabot[bot] in https://github.com/mailgun/mailgun-go/pull/520
* fix(mtypes): accept JSON null and empty string in timestamp unmarshaling by @tonycoder-hub in https://github.com/mailgun/mailgun-go/pull/530
* Add TODOs by @vtopc in https://github.com/mailgun/mailgun-go/pull/531

**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.20.0...v5.20.1

### [5.20.0] - 2026-11-11
#### Changed
* Support AU region by @vtopc in https://github.com/mailgun/mailgun-go/pull/516

* Bump github.com/go-chi/chi/v5 from 5.3.2 to 5.5.0 by @dependabot[bot] in https://github.com/mailgun/mailgun-go/pull/514
* Bump github.com/oapi-codegen/runtime from 1.6.0 to 1.7.0 by @dependabot[bot] in https://github.com/mailgun/mailgun-go/pull/504
* Bump github.com/oapi-codegen/runtime from 1.7.0 to 1.8.0 by @dependabot[bot] in https://github.com/mailgun/mailgun-go/pull/515

* dependabot for security-updates only by @vtopc in https://github.com/mailgun/mailgun-go/pull/517


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.19.4...v5.20.0

### [5.19.4] - 2026-10-14
#### Changed
* Bump github.com/go-chi/chi/v5 from 5.3.1 to 5.3.2 by @dependabot[bot] in https://github.com/mailgun/mailgun-go/pull/503
* DE-9853 test go 1.27.x by @vtopc in https://github.com/mailgun/mailgun-go/pull/509
* [DE-10345] Switch ListDomains to iter.Seq2 by @vtopc in https://github.com/mailgun/mailgun-go/pull/502
* DE-11100 Fix CreateMailingList by @vtopc in https://github.com/mailgun/mailgun-go/pull/511
* Do not deprecate ListDomains yet by @vtopc in https://github.com/mailgun/mailgun-go/pull/512


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.19.3...v5.19.4

### [5.19.3] - 2026-08-25
#### Changed
* Bump github.com/stretchr/testify from 1.11.1 to 1.12.1 by @dependabot[bot] in https://github.com/mailgun/mailgun-go/pull/505
* DE-9847 Fallback to RFC3339 in RFC2822Time parser by @vtopc in https://github.com/mailgun/mailgun-go/pull/507


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.19.2...v5.19.3

### [5.19.2] - 2026-08-17
#### Changed
* DE-1723 Fix payload format for CreateAPIKey by @vtopc in https://github.com/mailgun/mailgun-go/pull/500


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.19.1...v5.19.2

### [5.19.1] - 2026-08-10
#### Changed
* DE-1542 Add check to CalcAlertsHMAC by @vtopc in https://github.com/mailgun/mailgun-go/pull/498


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.19.0...v5.19.1

### [5.19.0] - 2026-08-09
#### Changed
* DE-1542 Add VerifyAlertsWebhookSignFromRequest, VerifyAlertsWebhookSign, and CalcAlertsHMAC functions to verify Alerts Webhooks by @vtopc in https://github.com/mailgun/mailgun-go/pull/496


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.18.1...v5.19.0

### [5.18.1] - 2026-08-05
#### Changed
* Update ValidateEmail to use provider_lookup parameter by @Teko012 in https://github.com/mailgun/mailgun-go/pull/493: **This might be a breaking change if you are using `ValidateEmail(ctx, email, false)`. The `false` will work now, and it won't do provider lookup!!!** 
* _Separate GHA CI workflow for linters by @vtopc in https://github.com/mailgun/mailgun-go/pull/492_
* _Bump the github-actions group across 1 directory with 3 updates by @dependabot[bot] in https://github.com/mailgun/mailgun-go/pull/490_

**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.18.0...v5.18.1

### [5.18.0] - 2026-08-01
#### Changed
* Bump github.com/oapi-codegen/runtime from 1.4.2 to 1.6.0 by @dependabot[bot] in https://github.com/mailgun/mailgun-go/pull/488
* Automate CHANGELOG.md update by @vtopc in https://github.com/mailgun/mailgun-go/pull/489


**Full Changelog**: https://github.com/mailgun/mailgun-go/compare/v5.17.0...v5.18.0

### [5.1.0 - 5.17.0]
TBA

### [5.0.0] - 2024-12-19
#### Changed
* **BREAKING**: Move all types into `mtypes` package for better organization and type safety
* **BREAKING**: Rename `NewMailgun()` to `New()` for consistency  
* **BREAKING**: Remove deprecated methods and fields from v4
* Module path updated to `/v5`
* Improved error handling and API response types
* See [v5.0.0 release notes](https://github.com/mailgun/mailgun-go/releases/tag/v5.0.0) and README migration guide for full details

### [4.23.0] - 2024-12-05
#### Added
* Add Analytics API support
* Add InboxReady API support  
* Add IP Warmups API support
* Add Subaccounts API support
* Add API keys management support
* Add more comprehensive domain management features

#### Changed
* Last v4 release before v5.0.0 major version bump
* See [v4.23.0 release notes](https://github.com/mailgun/mailgun-go/releases/tag/v4.23.0)

### [4.11.0] - 2023-08-08
#### Changed
* Expose mx-host and additional fields in events.DeliveryStatus

### [4.10.0] - 2023-07-27
#### Added
* Added `web_scheme` as a primary domain attribute

### [4.9.2] - 2023-07-03
#### Changed
* Added GHA workflow to mailgun-go
* Replace gorilla/mux with go-chi/chi/v5

### [4.9.1] - 2023-06-19
#### Changed
* Templates can set default From, no longer required when sending templated mails

### [4.9.0] - 2023-06-06
#### Added
* Added missing Total field in temporary failure stats
* Allow setting preferred reply method to mailing lists
* Added Send Time Optimization (STO) parameter support

### [4.8.2] - 2023-02-10
#### Added
* Add Event.ClientInfo.Bot field
* Add support for `web_scheme` in CreateDomain
* Add support for batch endpoints for adding bounces and complaints

#### Changed
* Change inline image example
* Fix setting template in examples

### [4.8.1] - 2022-05-27
#### Changed
* Added special case for Host headers

### [4.8.0] - 2022-05-27
#### Added
* Added CaptureCurlOutput for debugging

### [4.7.0] - 2022-05-27
#### Added
* Added AddOverrideHeader()

### [4.6.2] - 2022-05-23
#### Changed
* README improvement for EU domains
* Changed URL validation

### [4.6.1] - 2022-03-29
#### Changed
* Validate domain passed to Send()

### [4.6.0] - 2021-11-17
#### Changed
* Add a struct and a function to parse route forward hook payloads.
* Add missing VerifyAndReturnDomain method to the interface.

### [4.5.3] - 2021-08-30
#### Added
* Added result to v4 validation response

### [4.5.2] - 2021-06-28
#### Changed
* Change response for VerifyDomain method from (string, error) to (DomainResponse, error)

### [4.5.1] - 2021-04-12
#### Changed
* `MockServer` now locks internal resources for thread safety.

### [4.5.0] - 2021-04-09
#### Changed
* `MockServer` is now an interface, `NewMockServer()` now returns the interface.

### [4.4.1] - 2021-02-23
#### Changed
* Removed dependency on github.com/go-chi/chi

### [4.4.0] - 2021-02-22
#### Changed
* Added `SetTrackingOptions()` to suppport htmlonly option

### [4.3.4] - 2021-02-22
#### Changed
* Paging through results now clears the previous result before new fetch
* Added test for multiple attachments

### [4.3.3] - 2021-01-29
#### Added
* Added UpdateDomainTrackingWebPrefix()
* Add the `Risk` to the EmailVerification response attributes

### [4.3.2] - 2021-01-19
#### Added
* Added UpdateDomainDkimSelector()

### [4.3.1] - 2021-01-08
#### Changed
* Remove mustache from our list of supported template engines

### [4.3.0] - 2020-10-14
#### Changed
* Replaced easyjson with json-iterator when marshalling events
* Modified the mailgun.Event interface by removing the Marshaller interface from easyjson.
* Fixed failure while testing webhook via mailgun web console

### [4.2.0] - 2020-09-17
#### Added
* Added ListEventsWithDomain()

### [4.1.4] - 2020-08-20
#### Changes
* Added Storage to Accepted, Delivered and Failed events

### [4.1.3] - 2020-06-23
#### Changes
* UpdateTemplateVersion() now including the template html in the payload request

### [4.1.2] - 2020-06-10
#### Added
* Added DeleteBounceList method

### [4.1.1] - 2020-06-05
#### Changed
* Nows sets initial tag when creating a new template

### [4.1.0] - 2020-04-23
#### Changed
* Added EmailVerification.reason is now a []string (Fixes #217)

### [4.0.1] - 2020-03-10
#### Added
* Added SetTemplateVersion and SetTemplateRenderText methods to Message

### [4.0.0] - 2020-01-27
#### Changes
* Changed `UserVariables` type from `map[string]interface{}` to `interface{}`
  to handle truncated user-variable messages in events.
#### Added
* Add support for setting AMP content in messages

### [3.6.3] - 2019-12-03
#### Changes
* Calls to get stats now use epoch as the time format

### [3.6.2] - 2019-11-18
#### Added
* Added `AddTemplateVariable()` to make adding variables to templates 
  less confusing and error prone.

### [3.6.1] - 2019-10-24
#### Added
* Added `VerifyWebhookSignature()` to mailgun interface

### [3.6.1-rc.3] - 2019-07-16
#### Added
* APIBaseEU and APIBaseUS to help customers change regions
* Documented how to change regions in the README

### [3.6.1-rc.2] - 2019-07-01
#### Changes
* Fix the JSON response for `GetMember()`
* Typo in format string in max number of tags error

### [3.6.0] - 2019-06-26
#### Added
* Added UpdateClickTracking() to modify click tracking for a domain
* Added UpdateUnsubscribeTracking() to modify unsubscribe tracking for a domain
* Added UpdateOpenTracking() to modify open tracking for a domain

### [3.5.0] - 2019-05-21
#### Added
* Added notice in README about go dep bug.
* Added endpoints for webhooks in mock server
#### Changes
* Change names of some parameters on public methods to make their use clearer.
* Changed signature of `GetWebhook()` now returns []string.
* Changed signature of `ListWebhooks()` now returns map[string][]string.
* Both `GetWebhooks()` and `ListWebhooks()` now handle new and legacy webhooks properly.

### [3.4.0] - 2019-04-23
#### Added
* Added `Message.SetTemplate()` to allow sending with the body of a template.
#### Changes
* Changed signature of `CreateDomain()` moved password into `CreateDomainOptions`

### [3.4.0] - 2019-04-23
#### Added
* Added `Message.SetTemplate()` to allow sending with the body of a template.
#### Changes
* Changed signature of `CreateDomain()` moved password into `CreateDomainOptions`

### [3.3.2] - 2019-03-28
#### Changes
* Uncommented DeliveryStatus.Code and change it to an integer (See #175)
* Added UserVariables to all Message events (See #176)

### [3.3.1] - 2019-03-13
#### Changes
* Updated Template calls to reflect the most recent Template API changes.
* GetStoredMessage() now accepts a URL instead of an id
* Deprecated GetStoredMessageForURL()
* Deprecated GetStoredMessageRawForURL()
* Fixed GetUnsubscribed()

#### Added
* Added `GetStoredAttachment()`

#### Removed
* Method `DeleteStoredMessage()` mailgun API no long allows this call

### [3.3.0] - 2019-01-28
#### Changes
* Changed signature of CreateDomain() Now returns JSON response
* Changed signature of GetDomain() Now returns a single DomainResponse
* Clarified installation notes for non golang module users
* Changed 'Public Key' to 'Public Validation Key' in readme
* Fixed issue with Next() for limit/skip based iterators

#### Added
* Added VerifyDomain()

### [3.2.0] - 2019-01-21
#### Changes
* Deprecated mg.VerifyWebhookRequest()

#### Added
* Added mailgun.ParseEvent()
* Added mailgun.ParseEvents()
* Added mg.VerifyWebhookSignature()

### [3.1.0] - 2019-01-16
#### Changes
* Removed context.Context from ListDomains() signature
* ListEventOptions.Begin and End are no longer pointers to time.Time

#### Added
* Added mg.ReSend() to public Mailgun interface
* Added Message.SetSkipVerification()
* Added Message.SetRequireTLS()

### [3.0.0] - 2019-01-15
#### Added
* Added CHANGELOG
* Added `AddDomainIP()`
* Added `ListDomainIPS()`
* Added `DeleteDomainIP()`
* Added `ListIPS()`
* Added `GetIP()`
* Added `GetDomainTracking()`
* Added `GetDomainConnection()`
* Added `UpdateDomainConnection()`
* Added `CreateExport()`
* Added `ListExports()`
* Added `GetExports()`
* Added `GetExportLink()`
* Added `CreateTemplate()`
* Added `GetTemplate()`
* Added `UpdateTemplate()`
* Added `DeleteTemplate()`
* Added `ListTemplates()`
* Added `AddTemplateVersion()`
* Added `GetTemplateVersion()`
* Added `UpdateTemplateVersion()`
* Added `DeleteTemplateVersion()`
* Added `ListTemplateVersions()`

#### Changed
* Added a `mailgun.MockServer` which duplicates part of the mailgun API; suitable for testing
* `ListMailingLists()` now uses the `/pages` API and returns an iterator
* `ListMembers()` now uses the `/pages` API and returns an iterator
* Renamed public interface methods to be consistent. IE: `GetThing(), ListThing(), CreateThing()`
* Moved event objects into the `mailgun/events` package, so names like
  `MailingList` returned by API calls and `MailingList` as an event object
  don't conflict and confuse users.
* Now using context.Context for all network operations
* Test suite will run without MG_ env vars defined
* ListRoutes() now uses the iterator interface
* Added SkipNetworkTest()
* Renamed GetStatsTotals() to GetStats()
* Renamed GetUnsubscribes to ListUnsubscribes()
* Renamed Unsubscribe() to CreateUnsubscribe()
* Renamed RemoveUnsubscribe() to DeleteUnsubscribe()
* GetStats() now takes an `*opt` argument to pass optional parameters
* Modified GetUnsubscribe() to follow the API
* Now using golang modules
* ListCredentials() now returns an iterator
* ListUnsubscribes() now returns an paging iterator
* CreateDomain now accepts CreateDomainOption{}
* CreateDomain() now supports all optional parameters not just spam_action and wildcard.
* ListComplaints() now returns a page iterator
* Renamed `TagItem` to `Tag`
* ListBounces() now returns a page iterator
* API responses with CreatedAt fields are now unmarshalled into RFC2822
* DomainList() now returns an iterator
* Updated godoc documentation
* Renamed ApiBase to APIBase
* Updated copyright to 2019
* `ListEvents()` now returns a list of typed events

#### Removed
* Removed more deprecated types
* Removed gobuffalo/envy dependency
* Remove mention of the CLI in the README
* Removed mailgun cli from project
* Removed GetCode() from `Bounce` struct. Verified API returns 'string' and not 'int'
* Removed deprecated methods NewMessage and NewMIMEMessage
* Removed ginkgo and gomega tests
* Removed GetStats() As the /stats endpoint is depreciated
