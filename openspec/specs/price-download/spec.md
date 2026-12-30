# price-download Specification

## Purpose

Let each user download Google's public price lists with their own `gcloud` login, so the plugin has real prices without shipping a copy of them or asking for an API key.

## Requirements

### Requirement: The update command saves Google's lists

`update-prices` SHALL download the SKUs of Compute Engine, Cloud Storage, and Cloud SQL, and the machine types of every zone, following every page. It SHALL save each list with its download time in the user's cache folder, with every entry as Google sent it.

#### Scenario: A list has several pages

- **WHEN** Google returns a list in more than one page
- **THEN** the saved file holds the entries of every page, unchanged

Tested by: TestUpdate_AllLists_SavesEveryPageUnchanged

### Requirement: A failed update keeps the old files

When any download fails, `update-prices` SHALL exit 1, say why, and leave every saved file as it was.

#### Scenario: The last list fails

- **WHEN** one list cannot be downloaded after the others succeeded
- **THEN** no saved file changes and no temporary file is left behind

#### Scenario: An empty or incomplete list

- **WHEN** Google returns an empty list, omits a service, or reports a partial result
- **THEN** the update fails

Tested by: TestUpdate_FailedDownload_KeepsOldFiles, TestUpdate_IncompleteAnswer_Fails

### Requirement: Temporary failures are retried

A download SHALL retry a dropped connection and HTTP 429, 500, 502, 503, and 504 up to 3 times with a growing wait. It SHALL NOT retry any other status, and the error SHALL carry Google's message.

#### Scenario: Busy, then available

- **WHEN** Google answers 503 and then 200
- **THEN** the download succeeds

#### Scenario: Not allowed

- **WHEN** Google answers 403
- **THEN** the download fails after one request with Google's message

Tested by: TestGet_TemporaryFailure_IsRetried, TestGet_PermanentFailure_ReturnsGoogleMessage

### Requirement: The login comes from gcloud

`update-prices` SHALL take a short-lived token and the project from the `gcloud` command. The token SHALL NOT be saved, logged, or placed in an error. When `gcloud` is missing, has no login, or has no project, the error SHALL name the command that fixes it.

#### Scenario: gcloud is not set up

- **WHEN** `gcloud` is not installed, not signed in, or has no project
- **THEN** the command exits 1 and names the missing step

#### Scenario: A download fails

- **WHEN** a request that carried the token fails
- **THEN** neither the error nor the logs contain the token

Tested by: TestLogin_MissingSetup_NamesTheFix, TestGet_Failure_NeverShowsToken, TestBinary_UpdatePricesWithoutGcloud_ExitsOne
