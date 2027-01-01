# Web Terminal 1.0

Version\: `1.0`

- [Overview](#overview)
- [Shared concepts](#shared-concepts)
  - [The error envelope](#the-error-envelope)
  - [The wire version](#the-wire-version)
  - [Request ids](#request-ids)
  - [Accounts](#accounts)
  - [Request bodies](#request-bodies)
  - [Pages](#pages)
  - [Searching, sorting and counting a list](#searching-sorting-and-counting-a-list)
  - [Tags and If-Match](#tags-and-if-match)
  - [Sending a write again](#sending-a-write-again)
  - [Streams and live lists](#streams-and-live-lists)
  - [Caching, waits and HTTP versions](#caching-waits-and-http-versions)
  - [How the TypeScript client reads an answer](#how-the-typescript-client-reads-an-answer)
- [Area `auth`](#area-auth)
  - [`GET /api/auth/activity` auth.activity](#get-apiauthactivity-authactivity) - Answers a page of what happened on the account, and the tries to sign in that failed
  - [`POST /api/auth/address/begin` auth.address.begin](#post-apiauthaddressbegin-authaddressbegin) - Sends six digits to the address the signed-in account wants to have, or confirms with them the one it has; without mail the new address is the account's at once
  - [`POST /api/auth/address/finish` auth.address.finish](#post-apiauthaddressfinish-authaddressfinish) - Takes the six digits and gives the signed-in account the address they were sent to, confirmed
  - [`GET /api/auth/apikeys` auth.apikeys](#get-apiauthapikeys-authapikeys) - Lists the account's API keys, which a person needs no permission for and an API key needs api\_keys for
  - [`POST /api/auth/apikeys` auth.apikeys.create](#post-apiauthapikeys-authapikeyscreate) - Creates an API key and answers its secret once
  - [`DELETE /api/auth/apikeys/{id}` auth.apikeys.delete](#delete-apiauthapikeysid-authapikeysdelete) - Revokes one of the account's API keys, which a person needs no permission for and an API key needs api\_keys for
  - [`POST /api/auth/apikeys/{id}/pause` auth.apikeys.pause](#post-apiauthapikeysidpause-authapikeyspause) - Switches one of the account's API keys off, with every key below it, until it is resumed
  - [`POST /api/auth/apikeys/{id}/rename` auth.apikeys.rename](#post-apiauthapikeysidrename-authapikeysrename) - Renames one of the account's API keys, which a person needs no permission for and an API key needs api\_keys for
  - [`POST /api/auth/apikeys/{id}/resume` auth.apikeys.resume](#post-apiauthapikeysidresume-authapikeysresume) - Switches a paused API key on again, with the keys below it that were off for its sake
  - [`POST /api/auth/apikeys/{id}/rights` auth.apikeys.rights](#post-apiauthapikeysidrights-authapikeysrights) - Changes what one of the account's API keys may do, without a new secret
  - [`POST /api/auth/apikeys/{id}/rotate` auth.apikeys.rotate](#post-apiauthapikeysidrotate-authapikeysrotate) - Replaces an API key's secret and answers the new one once
  - [`GET /api/auth/apikeys/self` auth.apikeys.self](#get-apiauthapikeysself-authapikeysself) - Answers the API key the request came with\: what it may do and when it ends
  - [`GET /api/auth/browsers` auth.browsers](#get-apiauthbrowsers-authbrowsers) - Lists the browsers the account knows, since the person has signed in on them
  - [`DELETE /api/auth/browsers/{id}` auth.browsers.delete](#delete-apiauthbrowsersid-authbrowsersdelete) - Forgets one of the account's browsers and ends its sessions
  - [`POST /api/auth/browsers/forget-others` auth.browsers.forget\_others](#post-apiauthbrowsersforget-others-authbrowsersforget_others) - Ends every session of the account but the current one, and forgets every browser but its own
  - [`POST /api/auth/login/code` auth.login.code](#post-apiauthlogincode-authlogincode) - Completes a pending sign-in with an authenticator app code or, after a temporary password or a link by mail, answers the step that sets a new credential
  - [`POST /api/auth/login/link` auth.login.link](#post-apiauthloginlink-authloginlink) - Opens a link for a new password and answers the step that asks for the second factor or for the new password; the old one stays in force until the last step
  - [`POST /api/auth/login/passkey/begin` auth.login.passkey.begin](#post-apiauthloginpasskeybegin-authloginpasskeybegin) - Starts a passkey sign-in, unless the request's Origin header names another page
  - [`POST /api/auth/login/passkey/finish` auth.login.passkey.finish](#post-apiauthloginpasskeyfinish-authloginpasskeyfinish) - Finishes a passkey sign-in and answers the session
  - [`POST /api/auth/login/password` auth.login.password](#post-apiauthloginpassword-authloginpassword) - Signs in with a password and answers a session or a pending sign-in
  - [`POST /api/auth/login/recovery-code` auth.login.recovery\_code](#post-apiauthloginrecovery-code-authloginrecovery_code) - Checks a recovery code on a pending sign-in and answers the next step\: enrolling a new second factor or, after a temporary password or a link by mail, setting a new credential
  - [`POST /api/auth/login/second-passkey/begin` auth.login.second\_passkey.begin](#post-apiauthloginsecond-passkeybegin-authloginsecond_passkeybegin) - Starts the passkey assertion that completes a pending sign-in, unless the request's Origin header names another page
  - [`POST /api/auth/login/second-passkey/finish` auth.login.second\_passkey.finish](#post-apiauthloginsecond-passkeyfinish-authloginsecond_passkeyfinish) - Finishes the passkey assertion that completes a pending sign-in or, after a temporary password or a link by mail, answers the step that sets a new credential
  - [`POST /api/auth/login/set-passkey/begin` auth.login.set\_passkey.begin](#post-apiauthloginset-passkeybegin-authloginset_passkeybegin) - Starts the passkey registration that replaces a temporary password, or the password a link by mail is for, unless the request's Origin header names another page
  - [`POST /api/auth/login/set-passkey/finish` auth.login.set\_passkey.finish](#post-apiauthloginset-passkeyfinish-authloginset_passkeyfinish) - Finishes the passkey registration that replaces a temporary password, or the password a link by mail is for, and answers the credential set, with no session
  - [`POST /api/auth/login/set-password` auth.login.set\_password](#post-apiauthloginset-password-authloginset_password) - Sets the password chosen after a temporary password or a link by mail and answers the credential set, with no session, or a pending sign-in
  - [`POST /api/auth/login/task` auth.login.task](#post-apiauthlogintask-authlogintask) - Answers a task whose proof a password sign-in brings when it is asked for one; it names nobody, counts once, and is there only in an app that asks for such proofs
  - [`POST /api/auth/logout` auth.logout](#post-apiauthlogout-authlogout) - Ends the presented session and clears its cookie
  - [`GET /api/auth/me` auth.me](#get-apiauthme-authme) - Answers the signed-in account, its session and its sign-in methods
  - [`GET /api/auth/passkeys` auth.passkeys](#get-apiauthpasskeys-authpasskeys) - Lists the account's passkeys
  - [`POST /api/auth/passkeys/begin` auth.passkeys.begin](#post-apiauthpasskeysbegin-authpasskeysbegin) - Starts registering a new passkey on the account, unless the request's Origin header names another page
  - [`POST /api/auth/passkeys/finish` auth.passkeys.finish](#post-apiauthpasskeysfinish-authpasskeysfinish) - Finishes registering a passkey and answers it with any new recovery code
  - [`POST /api/auth/passkeys/{id}/remove` auth.passkeys.remove](#post-apiauthpasskeysidremove-authpasskeysremove) - Removes one of the account's passkeys
  - [`POST /api/auth/passkeys/{id}/rename` auth.passkeys.rename](#post-apiauthpasskeysidrename-authpasskeysrename) - Renames one of the account's passkeys
  - [`POST /api/auth/password/forgot` auth.password.forgot](#post-apiauthpasswordforgot-authpasswordforgot) - Sends a link for a new password by mail to the address, when an account has it that may use one; the answer is the same for every address
  - [`POST /api/auth/password/remove` auth.password.remove](#post-apiauthpasswordremove-authpasswordremove) - Removes the account's password
  - [`POST /api/auth/password/set` auth.password.set](#post-apiauthpasswordset-authpasswordset) - Sets or changes the account's password and answers any new recovery code
  - [`POST /api/auth/pending/passkey/begin` auth.pending.passkey.begin](#post-apiauthpendingpasskeybegin-authpendingpasskeybegin) - Starts the passkey registration a pending sign-in enrols, unless the request's Origin header names another page
  - [`POST /api/auth/pending/passkey/finish` auth.pending.passkey.finish](#post-apiauthpendingpasskeyfinish-authpendingpasskeyfinish) - Finishes a pending sign-in's passkey registration and signs in, or answers a temporary password's replacement set, with no session
  - [`POST /api/auth/pending/totp/begin` auth.pending.totp.begin](#post-apiauthpendingtotpbegin-authpendingtotpbegin) - Draws an authenticator app secret for a pending sign-in to enrol
  - [`POST /api/auth/pending/totp/finish` auth.pending.totp.finish](#post-apiauthpendingtotpfinish-authpendingtotpfinish) - Enrols a pending sign-in's authenticator app with its first code and signs in, or answers a temporary password's replacement set, with no session
  - [`POST /api/auth/profile/set-display-name` auth.profile.set\_display\_name](#post-apiauthprofileset-display-name-authprofileset_display_name) - Updates the signed-in account's profile
  - [`POST /api/auth/recovery-code` auth.recovery\_code](#post-apiauthrecovery-code-authrecovery_code) - Replaces the account's recovery code after a second-factor proof
  - [`GET /api/auth/rights` auth.rights](#get-apiauthrights-authrights) - Lists what people and API keys may do in this app, as a form shows it
  - [`GET /api/auth/security-log` auth.security\_log](#get-apiauthsecurity-log-authsecurity_log) - Answers a page of the security log
  - [`POST /api/auth/session/present` auth.session.present](#post-apiauthsessionpresent-authsessionpresent) - Reports that a page of the current session is open in front of its person, which counts as a use of it
  - [`POST /api/auth/session/renew` auth.session.renew](#post-apiauthsessionrenew-authsessionrenew) - Gives the current session another cookie once its own is an hour old, when the page of somebody using it asks
  - [`GET /api/auth/sessions` auth.sessions](#get-apiauthsessions-authsessions) - Lists the account's sessions
  - [`DELETE /api/auth/sessions/{id}` auth.sessions.delete](#delete-apiauthsessionsid-authsessionsdelete) - Ends one of the account's sessions
  - [`POST /api/auth/sessions/{id}/rename` auth.sessions.rename](#post-apiauthsessionsidrename-authsessionsrename) - Renames one of the account's sessions
  - [`POST /api/auth/sessions/revoke-others` auth.sessions.revoke\_others](#post-apiauthsessionsrevoke-others-authsessionsrevoke_others) - Ends every session of the account but the current one
  - [`POST /api/auth/setup/password` auth.setup.password](#post-apiauthsetuppassword-authsetuppassword) - Creates the first account with a password and answers a session or a pending sign-in
  - [`GET /api/auth/state` auth.state](#get-apiauthstate-authstate) - Answers what the sign-in screen offers\: setup, the sign-in methods and what needs HTTPS
  - [`POST /api/auth/stepup/code` auth.stepup.code](#post-apiauthstepupcode-authstepupcode) - Steps up the current session with an authenticator app code
  - [`POST /api/auth/stepup/passkey/begin` auth.stepup.passkey.begin](#post-apiauthstepuppasskeybegin-authstepuppasskeybegin) - Starts the passkey assertion that steps up the current session, unless the request's Origin header names another page
  - [`POST /api/auth/stepup/passkey/finish` auth.stepup.passkey.finish](#post-apiauthstepuppasskeyfinish-authstepuppasskeyfinish) - Finishes the passkey assertion that steps up the current session
  - [`POST /api/auth/stepup/password` auth.stepup.password](#post-apiauthstepuppassword-authstepuppassword) - Steps up the current session with the account's password, and a code of the authenticator app beside it for whoever has one
  - [`POST /api/auth/totp/begin` auth.totp.begin](#post-apiauthtotpbegin-authtotpbegin) - Draws a new authenticator app secret for the account to enrol
  - [`POST /api/auth/totp/finish` auth.totp.finish](#post-apiauthtotpfinish-authtotpfinish) - Enrols or replaces the account's authenticator app and answers any new recovery code
  - [`POST /api/auth/totp/remove` auth.totp.remove](#post-apiauthtotpremove-authtotpremove) - Removes the account's authenticator app
  - [`GET /api/auth/webauthn/signals` auth.webauthn.signals](#get-apiauthwebauthnsignals-authwebauthnsignals) - Answers the passkeys and user details the browser's WebAuthn signal calls report
  - [`GET /.well-known/change-password` auth.well\_known.change\_password](#get-well-knownchange-password-authwell_knownchange_password) - Redirects a password manager to the app's change-password page
  - [`GET /.well-known/passkey-endpoints` auth.well\_known.passkey\_endpoints](#get-well-knownpasskey-endpoints-authwell_knownpasskey_endpoints) - Answers a credential manager the app's passkey pages and the algorithms a registration offers while passkeys work
- [Area `backups`](#area-backups)
  - [`GET /api/backups/attempts/{attempt}` backups.attempts.get](#get-apibackupsattemptsattempt-backupsattemptsget) - Read how an attempt went
  - [`POST /api/backups/back` backups.back](#post-apibackupsback-backupsback) - Go back to an earlier state
  - [`GET /api/backups/folders` backups.folders](#get-apibackupsfolders-backupsfolders) - Read the folders to choose from
  - [`POST /api/backups/make` backups.make](#post-apibackupsmake-backupsmake) - Make a backup now
  - [`POST /api/backups/move` backups.move](#post-apibackupsmove-backupsmove) - Choose the folder for the backups
  - [`GET /api/backups/replaced` backups.replaced](#get-apibackupsreplaced-backupsreplaced) - Read the earlier states of the app
  - [`POST /api/backups/restore` backups.restore](#post-apibackupsrestore-backupsrestore) - Bring a backup back
  - [`GET /api/backups/runs` backups.runs](#get-apibackupsruns-backupsruns) - Read which backups there are
  - [`DELETE /api/backups/runs/{run}` backups.runs.delete](#delete-apibackupsrunsrun-backupsrunsdelete) - Delete a backup
  - [`POST /api/backups/settings` backups.settings](#post-apibackupssettings-backupssettings) - Bring back the settings of a backup alone
  - [`GET /api/backups/setup/folders` backups.setup.folders](#get-apibackupssetupfolders-backupssetupfolders) - Read the folders to choose from during the setup
  - [`POST /api/backups/setup/move` backups.setup.move](#post-apibackupssetupmove-backupssetupmove) - Choose the folder for the backups during the setup
  - [`POST /api/backups/setup/restore` backups.setup.restore](#post-apibackupssetuprestore-backupssetuprestore) - Bring a backup back during the setup
  - [`GET /api/backups/setup/runs` backups.setup.runs](#get-apibackupssetupruns-backupssetupruns) - Read which backups there are during the setup
  - [`GET /api/backups/setup/state` backups.setup.state](#get-apibackupssetupstate-backupssetupstate) - Read how the backups stand during the setup
  - [`GET /api/backups/state` backups.state](#get-apibackupsstate-backupsstate) - Read how the backups stand
  - [`POST /api/backups/withdraw` backups.withdraw](#post-apibackupswithdraw-backupswithdraw) - Take back what waits for the restart
- [Area `document`](#area-document)
  - [`GET /.well-known/api-catalog` document.api\_catalog](#get-well-knownapi-catalog-documentapi_catalog) - Read the API catalog
  - [`GET /api/openapi.json` document.get](#get-apiopenapijson-documentget) - Read the API document
  - [`GET /api/reference` document.reference](#get-apireference-documentreference) - Read the API reference
  - [`GET /api/version` document.version](#get-apiversion-documentversion) - Read the API version
- [Area `lists`](#area-lists)
  - [`GET /api/lists/live` lists.live](#get-apilistslive-listslive) - Hear when a list changes
  - [`GET /api/lists/now` lists.now](#get-apilistsnow-listsnow) - Ask at which version lists are
- [Area `needs`](#area-needs)
  - [`GET /api/needs` needs.list](#get-apineeds-needslist) - List what waits for you
  - [`POST /api/needs/mute` needs.mute](#post-apineedsmute-needsmute) - Mute what waits
  - [`POST /api/needs/seen` needs.seen](#post-apineedsseen-needsseen) - Say that you have seen the list
  - [`POST /api/needs/unmute` needs.unmute](#post-apineedsunmute-needsunmute) - End a mute
- [Area `settings`](#area-settings)
  - [`GET /api/settings/backups` settings.backups.get](#get-apisettingsbackups-settingsbackupsget) - Read the settings Backups
  - [`PUT /api/settings/backups` settings.backups.save](#put-apisettingsbackups-settingsbackupssave) - Save the settings Backups
  - [`POST /api/settings/backups/check` settings.backups.save.check](#post-apisettingsbackupscheck-settingsbackupssavecheck) - Check settings.backups.save
  - [`GET /api/settings/changes` settings.changes](#get-apisettingschanges-settingschanges) - Page through the history of the settings
  - [`POST /api/settings/confirm` settings.confirm](#post-apisettingsconfirm-settingsconfirm) - Say that the settings are right
  - [`GET /api/settings/export` settings.export](#get-apisettingsexport-settingsexport) - Take the settings away as a file
  - [`GET /api/settings/general` settings.general.get](#get-apisettingsgeneral-settingsgeneralget) - Read the settings General
  - [`PUT /api/settings/general` settings.general.save](#put-apisettingsgeneral-settingsgeneralsave) - Save the settings General
  - [`POST /api/settings/general/check` settings.general.save.check](#post-apisettingsgeneralcheck-settingsgeneralsavecheck) - Check settings.general.save
  - [`POST /api/settings/import` settings.import](#post-apisettingsimport-settingsimport) - Bring a file of settings in
  - [`POST /api/settings/import/check` settings.import.check](#post-apisettingsimportcheck-settingsimportcheck) - Say what a file of settings would change
  - [`GET /api/settings/log` settings.log.get](#get-apisettingslog-settingslogget) - Read the settings Log
  - [`PUT /api/settings/log` settings.log.save](#put-apisettingslog-settingslogsave) - Save the settings Log
  - [`POST /api/settings/log/check` settings.log.save.check](#post-apisettingslogcheck-settingslogsavecheck) - Check settings.log.save
  - [`GET /api/settings/sections` settings.sections](#get-apisettingssections-settingssections) - List the sections of the settings
  - [`GET /api/settings/shell` settings.shell.get](#get-apisettingsshell-settingsshellget) - Read the settings Shell
  - [`PUT /api/settings/shell` settings.shell.save](#put-apisettingsshell-settingsshellsave) - Save the settings Shell
  - [`POST /api/settings/shell/check` settings.shell.save.check](#post-apisettingsshellcheck-settingsshellsavecheck) - Check settings.shell.save
  - [`GET /api/settings/tabs` settings.tabs.get](#get-apisettingstabs-settingstabsget) - Read the settings Tabs
  - [`PUT /api/settings/tabs` settings.tabs.save](#put-apisettingstabs-settingstabssave) - Save the settings Tabs
  - [`POST /api/settings/tabs/check` settings.tabs.save.check](#post-apisettingstabscheck-settingstabssavecheck) - Check settings.tabs.save
  - [`GET /api/settings/terminals` settings.terminals.get](#get-apisettingsterminals-settingsterminalsget) - Read the settings Terminals
  - [`PUT /api/settings/terminals` settings.terminals.save](#put-apisettingsterminals-settingsterminalssave) - Save the settings Terminals
  - [`POST /api/settings/terminals/check` settings.terminals.save.check](#post-apisettingsterminalscheck-settingsterminalssavecheck) - Check settings.terminals.save
- [Area `signin`](#area-signin)
  - [`GET /api/signin/address` signin.address.get](#get-apisigninaddress-signinaddressget) - Read the settings Address
  - [`PUT /api/signin/address` signin.address.save](#put-apisigninaddress-signinaddresssave) - Save the settings Address
  - [`POST /api/signin/address/check` signin.address.save.check](#post-apisigninaddresscheck-signinaddresssavecheck) - Check signin.address.save
  - [`GET /api/signin/changes` signin.changes](#get-apisigninchanges-signinchanges) - Page through the history of the settings
  - [`GET /api/signin/export` signin.export](#get-apisigninexport-signinexport) - Take the settings away as a file
  - [`GET /api/signin/factors` signin.factors.get](#get-apisigninfactors-signinfactorsget) - Read the settings How people sign in
  - [`PUT /api/signin/factors` signin.factors.save](#put-apisigninfactors-signinfactorssave) - Save the settings How people sign in
  - [`POST /api/signin/factors/check` signin.factors.save.check](#post-apisigninfactorscheck-signinfactorssavecheck) - Check signin.factors.save
  - [`POST /api/signin/import` signin.import](#post-apisigninimport-signinimport) - Bring a file of settings in
  - [`GET /api/signin/reach` signin.reach.get](#get-apisigninreach-signinreachget) - Read the settings Proxies, certificate and monitoring
  - [`PUT /api/signin/reach` signin.reach.save](#put-apisigninreach-signinreachsave) - Save the settings Proxies, certificate and monitoring
  - [`POST /api/signin/reach/check` signin.reach.save.check](#post-apisigninreachcheck-signinreachsavecheck) - Check signin.reach.save
  - [`GET /api/signin/sections` signin.sections](#get-apisigninsections-signinsections) - List the sections of the settings
  - [`GET /api/signin/stay` signin.stay.get](#get-apisigninstay-signinstayget) - Read the settings How long somebody stays signed in
  - [`PUT /api/signin/stay` signin.stay.save](#put-apisigninstay-signinstaysave) - Save the settings How long somebody stays signed in
  - [`POST /api/signin/stay/check` signin.stay.save.check](#post-apisigninstaycheck-signinstaysavecheck) - Check signin.stay.save
- [Area `status`](#area-status)
  - [`GET /api/status/codes/all` status.codes.all](#get-apistatuscodesall-statuscodesall) - List what can be wrong
  - [`GET /api/status` status.get](#get-apistatus-statusget) - Read what is wrong now
- [Area `terminals`](#area-terminals)
  - [`GET /api/terminals/all` terminals.all](#get-apiterminalsall-terminalsall) - List all terminals
  - [`POST /api/terminals/{id}/close` terminals.close](#post-apiterminalsidclose-terminalsclose) - Close a terminal
  - [`POST /api/terminals` terminals.create](#post-apiterminals-terminalscreate) - Open a terminal
  - [`POST /api/terminals/{id}/hint` terminals.hint](#post-apiterminalsidhint-terminalshint) - Guess a title for a terminal
  - [`GET /api/terminals/messages` terminals.messages](#get-apiterminalsmessages-terminalsmessages) - List what programs said
  - [`POST /api/terminals/{id}/move` terminals.move](#post-apiterminalsidmove-terminalsmove) - Move a terminal
  - [`GET /api/terminals/{id}/open` terminals.open](#get-apiterminalsidopen-terminalsopen) - Connect to a terminal
  - [`GET /api/terminals/{id}/open/check` terminals.open.check](#get-apiterminalsidopencheck-terminalsopencheck) - Check terminals.open
  - [`POST /api/terminals/{id}/rename` terminals.rename](#post-apiterminalsidrename-terminalsrename) - Give a terminal a name
  - [`POST /api/terminals/{id}/seen` terminals.seen](#post-apiterminalsidseen-terminalsseen) - Say that a terminal was seen
- [Errors](#errors)
- [Shapes](#shapes)
  - [Shape `AccountView`](#shape-accountview)
  - [Shape `ActivityEntryView`](#shape-activityentryview)
  - [Shape `ActivityView`](#shape-activityview)
  - [Shape `Address`](#shape-address)
  - [Shape `AddressCodeRequest`](#shape-addresscoderequest)
  - [Shape `AddressInput`](#shape-addressinput)
  - [Shape `AddressRequest`](#shape-addressrequest)
  - [Shape `AddressWaitingView`](#shape-addresswaitingview)
  - [Shape `Asked`](#shape-asked)
  - [Shape `Attempt`](#shape-attempt)
  - [Shape `AuthenticationResponseJSON`](#shape-authenticationresponsejson)
  - [Shape `AuthenticatorAssertionResponseJSON`](#shape-authenticatorassertionresponsejson)
  - [Shape `AuthenticatorAttestationResponseJSON`](#shape-authenticatorattestationresponsejson)
  - [Shape `Back`](#shape-back)
  - [Shape `BackupChange`](#shape-backupchange)
  - [Shape `BackupCondition`](#shape-backupcondition)
  - [Shape `BrowserView`](#shape-browserview)
  - [Shape `CeremonyResponse`](#shape-ceremonyresponse)
  - [Shape `Change`](#shape-change)
  - [Shape `ChangedTable`](#shape-changedtable)
  - [Shape `Checked`](#shape-checked)
  - [Shape `CheckedField`](#shape-checkedfield)
  - [Shape `CheckedFile`](#shape-checkedfile)
  - [Shape `CheckedWarning`](#shape-checkedwarning)
  - [Shape `ClosedValue`](#shape-closedvalue)
  - [Shape `Code`](#shape-code)
  - [Shape `CodeRequest`](#shape-coderequest)
  - [Shape `Condition`](#shape-condition)
  - [Shape `ConditionCode`](#shape-conditioncode)
  - [Shape `CreatedTerminal`](#shape-createdterminal)
  - [Shape `CredentialParameter`](#shape-credentialparameter)
  - [Shape `CredentialSetResponse`](#shape-credentialsetresponse)
  - [Shape `CurrentSessionView`](#shape-currentsessionview)
  - [Shape `Effect`](#shape-effect)
  - [Shape `EnrolledResponse`](#shape-enrolledresponse)
  - [Shape `EnrolmentOutcome`](#shape-enrolmentoutcome)
  - [Shape `Envelope`](#shape-envelope)
  - [Shape `EnvelopeField`](#shape-envelopefield)
  - [Shape `EnvelopeRange`](#shape-enveloperange)
  - [Shape `FactKind`](#shape-factkind)
  - [Shape `FactSpec`](#shape-factspec)
  - [Shape `FactorRemovalRequest`](#shape-factorremovalrequest)
  - [Shape `Factors`](#shape-factors)
  - [Shape `FactorsInput`](#shape-factorsinput)
  - [Shape `Facts`](#shape-facts)
  - [Shape `FailedTriesView`](#shape-failedtriesview)
  - [Shape `Fault`](#shape-fault)
  - [Shape `File`](#shape-file)
  - [Shape `Folder`](#shape-folder)
  - [Shape `Folders`](#shape-folders)
  - [Shape `GeneralSettings`](#shape-generalsettings)
  - [Shape `GeneralSettingsInput`](#shape-generalsettingsinput)
  - [Shape `Imported`](#shape-imported)
  - [Shape `KeyCreatedResponse`](#shape-keycreatedresponse)
  - [Shape `KeyRightsRequest`](#shape-keyrightsrequest)
  - [Shape `KeyView`](#shape-keyview)
  - [Shape `Level`](#shape-level)
  - [Shape `List_Change`](#shape-list_change)
  - [Shape `ListsWord`](#shape-listsword)
  - [Shape `Log`](#shape-log)
  - [Shape `LogActorView`](#shape-logactorview)
  - [Shape `LogClassView`](#shape-logclassview)
  - [Shape `LogEntryView`](#shape-logentryview)
  - [Shape `LogInput`](#shape-loginput)
  - [Shape `LogLevel`](#shape-loglevel)
  - [Shape `LogOrder`](#shape-logorder)
  - [Shape `LoginRequest`](#shape-loginrequest)
  - [Shape `LoginTaskResponse`](#shape-logintaskresponse)
  - [Shape `Marked`](#shape-marked)
  - [Shape `MeResponse`](#shape-meresponse)
  - [Shape `MethodsView`](#shape-methodsview)
  - [Shape `Move`](#shape-move)
  - [Shape `Muted`](#shape-muted)
  - [Shape `NameRequest`](#shape-namerequest)
  - [Shape `NeedLevel`](#shape-needlevel)
  - [Shape `NeedList`](#shape-needlist)
  - [Shape `NeedRow`](#shape-needrow)
  - [Shape `NewKeyRequest`](#shape-newkeyrequest)
  - [Shape `NewTerminal`](#shape-newterminal)
  - [Shape `NoSecrets`](#shape-nosecrets)
  - [Shape `NotReadyReason`](#shape-notreadyreason)
  - [Shape `Outcome`](#shape-outcome)
  - [Shape `PasskeyCapabilities`](#shape-passkeycapabilities)
  - [Shape `PasskeyEndpointsResponse`](#shape-passkeyendpointsresponse)
  - [Shape `PasskeyRegisteredResponse`](#shape-passkeyregisteredresponse)
  - [Shape `PasskeySignalAccepted`](#shape-passkeysignalaccepted)
  - [Shape `PasskeySignalUser`](#shape-passkeysignaluser)
  - [Shape `PasskeySignals`](#shape-passkeysignals)
  - [Shape `PasskeySignedInResponse`](#shape-passkeysignedinresponse)
  - [Shape `PasskeyStepOutcome`](#shape-passkeystepoutcome)
  - [Shape `PasskeyView`](#shape-passkeyview)
  - [Shape `PasswordChangeRequest`](#shape-passwordchangerequest)
  - [Shape `PasswordForgotRequest`](#shape-passwordforgotrequest)
  - [Shape `PasswordLengthView`](#shape-passwordlengthview)
  - [Shape `PasswordRemoveRequest`](#shape-passwordremoverequest)
  - [Shape `PasswordRequest`](#shape-passwordrequest)
  - [Shape `Past`](#shape-past)
  - [Shape `Pending`](#shape-pending)
  - [Shape `PendingByLink`](#shape-pendingbylink)
  - [Shape `PendingTOTPBeginResponse`](#shape-pendingtotpbeginresponse)
  - [Shape `ProfileRequest`](#shape-profilerequest)
  - [Shape `RangeUnit`](#shape-rangeunit)
  - [Shape `Reach`](#shape-reach)
  - [Shape `ReachInput`](#shape-reachinput)
  - [Shape `RecoveryCodeIssuedResponse`](#shape-recoverycodeissuedresponse)
  - [Shape `RecoveryCodeResponse`](#shape-recoverycoderesponse)
  - [Shape `Refused`](#shape-refused)
  - [Shape `RegistrationResponseJSON`](#shape-registrationresponsejson)
  - [Shape `Replaced`](#shape-replaced)
  - [Shape `Replacer`](#shape-replacer)
  - [Shape `Restore`](#shape-restore)
  - [Shape `Right`](#shape-right)
  - [Shape `RightView`](#shape-rightview)
  - [Shape `Run`](#shape-run)
  - [Shape `Runs`](#shape-runs)
  - [Shape `Save_Address_NoSecrets`](#shape-save_address_nosecrets)
  - [Shape `Save_Factors_NoSecrets`](#shape-save_factors_nosecrets)
  - [Shape `Save_GeneralSettings_NoSecrets`](#shape-save_generalsettings_nosecrets)
  - [Shape `Save_Log_NoSecrets`](#shape-save_log_nosecrets)
  - [Shape `Save_Reach_NoSecrets`](#shape-save_reach_nosecrets)
  - [Shape `Save_Settings_NoSecrets`](#shape-save_settings_nosecrets)
  - [Shape `Save_Shell_NoSecrets`](#shape-save_shell_nosecrets)
  - [Shape `Save_Stay_NoSecrets`](#shape-save_stay_nosecrets)
  - [Shape `Save_Tabs_NoSecrets`](#shape-save_tabs_nosecrets)
  - [Shape `Save_Terminals_NoSecrets`](#shape-save_terminals_nosecrets)
  - [Shape `Saved`](#shape-saved)
  - [Shape `SecondFactorProof`](#shape-secondfactorproof)
  - [Shape `SecretState`](#shape-secretstate)
  - [Shape `SectionEffect`](#shape-sectioneffect)
  - [Shape `SectionLoss`](#shape-sectionloss)
  - [Shape `SectionState`](#shape-sectionstate)
  - [Shape `Sections`](#shape-sections)
  - [Shape `SecurityLogView`](#shape-securitylogview)
  - [Shape `SessionRenewedResponse`](#shape-sessionrenewedresponse)
  - [Shape `SessionView`](#shape-sessionview)
  - [Shape `SetPasskeyBeginRequest`](#shape-setpasskeybeginrequest)
  - [Shape `SetPasswordRequest`](#shape-setpasswordrequest)
  - [Shape `Settings`](#shape-settings)
  - [Shape `SettingsInput`](#shape-settingsinput)
  - [Shape `SettingsOf`](#shape-settingsof)
  - [Shape `SetupPasswordRequest`](#shape-setuppasswordrequest)
  - [Shape `Shell`](#shape-shell)
  - [Shape `ShellInput`](#shape-shellinput)
  - [Shape `SignInOutcome`](#shape-signinoutcome)
  - [Shape `SignedInResponse`](#shape-signedinresponse)
  - [Shape `SoundNote`](#shape-soundnote)
  - [Shape `State`](#shape-state)
  - [Shape `StateResponse`](#shape-stateresponse)
  - [Shape `Status`](#shape-status)
  - [Shape `Stay`](#shape-stay)
  - [Shape `StayInput`](#shape-stayinput)
  - [Shape `StepUpCodeRequest`](#shape-stepupcoderequest)
  - [Shape `TOTPBeginResponse`](#shape-totpbeginresponse)
  - [Shape `TOTPFinishRequest`](#shape-totpfinishrequest)
  - [Shape `TOTPView`](#shape-totpview)
  - [Shape `Tabs`](#shape-tabs)
  - [Shape `TabsInput`](#shape-tabsinput)
  - [Shape `Terminal`](#shape-terminal)
  - [Shape `TerminalActivity`](#shape-terminalactivity)
  - [Shape `TerminalEndReason`](#shape-terminalendreason)
  - [Shape `TerminalHint`](#shape-terminalhint)
  - [Shape `TerminalList`](#shape-terminallist)
  - [Shape `TerminalMessage`](#shape-terminalmessage)
  - [Shape `TerminalMessages`](#shape-terminalmessages)
  - [Shape `TerminalMove`](#shape-terminalmove)
  - [Shape `TerminalName`](#shape-terminalname)
  - [Shape `TerminalSeen`](#shape-terminalseen)
  - [Shape `TerminalStatus`](#shape-terminalstatus)
  - [Shape `Terminals`](#shape-terminals)
  - [Shape `TerminalsInput`](#shape-terminalsinput)
  - [Shape `TicketRequest`](#shape-ticketrequest)
  - [Shape `TokenRequest`](#shape-tokenrequest)
  - [Shape `Trouble`](#shape-trouble)
  - [Shape `Upstream`](#shape-upstream)
  - [Shape `VersionAnswer`](#shape-versionanswer)
  - [Shape `View_Address`](#shape-view_address)
  - [Shape `View_Factors`](#shape-view_factors)
  - [Shape `View_GeneralSettings`](#shape-view_generalsettings)
  - [Shape `View_Log`](#shape-view_log)
  - [Shape `View_Reach`](#shape-view_reach)
  - [Shape `View_Settings`](#shape-view_settings)
  - [Shape `View_Shell`](#shape-view_shell)
  - [Shape `View_Stay`](#shape-view_stay)
  - [Shape `View_Tabs`](#shape-view_tabs)
  - [Shape `View_Terminals`](#shape-view_terminals)
  - [Shape `Which`](#shape-which)
  - [Shape `WhichInput`](#shape-whichinput)
  - [Shape `Why`](#shape-why)
  - [Shape `Withdraw`](#shape-withdraw)
  - [Shape `muteRequest`](#shape-muterequest)
  - [Shape `seenRequest`](#shape-seenrequest)
  - [Shape `unmuteRequest`](#shape-unmuterequest)

## Overview

The API of Web Terminal\: everything a person can do has a call, and a program does the same with an API key.

## Shared concepts

### The error envelope

Every refusal is one JSON object of at most 65,536 bytes (`MaxEnvelopeBytes` in Go, `MAX_ENVELOPE_BYTES` in TypeScript), decoded from its bytes by the same rules in Go (`DecodeEnvelope`) and TypeScript (`decodeEnvelope`)\: UTF-8 text with no byte order mark, nested at most 10,000 deep, naming no member twice in any object ([RFC 7493](https://www.rfc-editor.org/rfc/rfc7493) section 2.3), and each integer member a number whose exact value is a whole number, so `1.5e3` is 1500 and `1.00000000000000001` is no `retry_after_ms`. A reader reads an error body to that budget at most and treats a longer one as a failed read; the binder cuts a refusal's `fields` to fit it. The budget is apart from any download limit.

Its members are\:

- `code`\: required, one or more lowercase ASCII letters, digits and `_`.
- `message`\: required, at most 4 KiB.
- `remediation`\: required, at most 4 KiB.
- `request_id`\: required, this request's id, except that a replayed answer keeps the first request's.
- `reason`\: optional, the same grammar as `code`, at most 64 bytes.
- `fields`\: optional, at most 100 entries of `path`, `code`, `message` and, only on code `range`, `range`\: `of` (`value`, `characters`, `bytes` or `items`) with optional `min` and `max`, integers within ±(2^53 - 1) and `min` at most `max`. The writer writes a `path` in errcode's grammar (dotted members, each an ASCII letter then letters, digits and `_` in the case the row declares, each with optional `[...]` elements of 1 to 128 bytes), a `code` that is one of errcode's eight field codes or a code of the row's union, and the `message` itself\: one fixed sentence per field code, or the row code's remediation.
- `retry_after_ms`\: optional, an integer from 0 to 2^53 - 1.
- `upstream`\: optional, the other service behind a failure\: `service`, required, in the same grammar, and `status`, optional, from 100 to 599.
- `detail`\: optional, the code's typed detail\: a JSON object with at most 100 members per object and 100 items per array, nested at most 8 deep (the detail itself is 1), at most 4 KiB as RFC 8785 encodes it, and every string, member names included, one line of at most 512 bytes.

A known member present as `null` breaks its rule, and an unknown member is ignored, `null` or not. `internal_error` carries the message `internal error` and no optional member. The binder answers `internal_not_run` (500, `no_effect`) for a failure it knows had no effect, such as a reader's or a store lookup's panic before the handler ran, or an admission its row cannot take, so `internal_error` always means the request may have run. On a `Keyed` row, a panic while the request is read into the row's types is settled with the run, and answers `outcome_unknown` unless settlement finds a record of the run's credential and request ([Idempotency](https://github.com/cplieger/go/blob/dev/httpwire/docs/binder.md#idempotency)). [Answers and errors](https://github.com/cplieger/go/blob/dev/httpwire/docs/binder.md#answers-and-errors), in the server's guide, says when the server answers one code in place of another. No member carries another service's text\: a handler words a reason itself, in `message`, a `reason` or a typed `detail`, from facts it checked.

A refusal sent as written before the binder reads a `Keyed` row's idempotency slot carries `pre_lookup` in the document's `x-error-codes`\: it reports nothing about the key, so a resend under the same key may run. Whether the request had an effect is `no_effect`'s alone, which a `pre_lookup` code may lack, such as a guard's throttle that still counts the request. A `Keyed` row's own code is never `pre_lookup`.

`outcome_unknown` (502) answers a write whose effect is not known\: it may have run. A client sends an operation whose `x-resend` is `key` or `tag` again by itself, as "Sending a write again" says; of any other, and when that time is over, the person reads the result before sending it again. A row's union holds it exactly when the row can answer it. On a `Keyed` row the binder answers it to a run whose outcome the store does not establish, and a resend under the key replays the record that run committed or runs once more; it is httpwire's own code, never kept from a handler. Any other write answers it through an `Owners` mapping that sends a store's unknown-commit error to it. A row that records an outside write's state answers a success naming that state, and `outcome_unknown` only when nobody knows whether that record was saved.

`action_unresolved` (409, `no_effect`) is a handler's refusal of a press while an earlier act on the same object has no settled outcome (app API layer guide 4.7); httpwire never answers it on its own. Its detail, `ActionUnresolved` in Go, carries `action_id`, the row that holds that act's state, and `since`, the time of the press it waits on. The code has no fixed delay\: an answer carries `retry_after_ms` and `Retry-After` when the handler sets `Error.RetryAfter` to the time left in the act's bound. An app's catalog set may give it other words but not another detail type. A `Keyed` row's handler that answers it keeps it, so a resend under the key replays it.

### The wire version

Every answer carries `Wire-Version`, the API's version as two numbers such as `3.4`, whatever a handler set. The first number grows when a client built for the version before can no longer rely on the API, and the second when something is added. So a client built for 3.4 works with 3.4 and every later 3 version, and neither with 3.3 nor with 4.0. A corrected text raises neither number. The row `document.version`, where the API serves it, answers the same number as JSON without a sign-in.

A write may name in `Wire-Version` the version its client was built for, and a `Keyed` write must. A version this API does not serve answers `wire_mismatch` (409), and so do a `Keyed` write naming none, a value that is no version, and two values that differ. Any other write naming none passes, whatever version the API has. The binder answers `wire_mismatch` before any handler, so it says that this request did nothing, and a client reads it with `no_effect` and `pre_lookup` whatever the document says. Any other answer to a write whose client this API does not serve is unknown to that client.

A `Keyed` write sent again gets its kept answer after an update of the server too, also from a version that no longer serves its client, and that answer carries the `Wire-Version` the request names. The version is part of what makes two requests the same, so a client built for 3.5 or 4.0 never gets an answer kept for one built for 3.4, which it may not be able to read. A `Keyed` write for a version this API does not serve is refused only once its key's lookup found no kept answer, so what the lookup itself refuses comes first. The refusal says nothing about an earlier request with the same key.

### Request ids

`X-Request-Id` goes both ways. An API answers with its context's id when that is valid, else the request's first `X-Request-Id` when that is valid, else a fresh one; a `Keyed` row's request always gets a fresh one, never the inbound one. A refusal written in front of the APIs, as `ListenerResponder` writes one, or by `Catalog.WriteError` outside an API reads no inbound header\: its id is the context's when valid, else the valid id the response already holds when it holds only one, else a fresh one. Every answer's `X-Request-Id` is this request's id, whatever a handler set, and a refusal's `request_id` is the same id, except that a replayed answer's body keeps the first request's.

### Accounts

`Account-Expect` is a request header\: one sf-string naming the account the request was built for, `""` signed out. A `Public` row ignores it. On any other row, a malformed one, two field lines, one naming another account than the principal's, `""` from a principal that is not signed out (an API key included), any value from a principal with no account hint, or none on a session's write, on a session's check of a WebSocket or on any write to a row that signs a principal in or out, answers `account_mismatch` (409); any other request naming none passes. A page can give a WebSocket no header, so a session names the account in its address, as `account_expect` with the account hint alone and no quotes; none, another one or two of them answer `account_mismatch` too. A row with `x-admitted-by` is checked by the adapter that member names. It holds a request that carries a session or an API key to the same rules, on a `Public` row too where it acts on that session, such as a sign-out. It asks for no account where nobody is known yet, such as at a sign-in.

`Account-Hint` is an answer header\: an sf-string naming a protected row's session account, `""` for a key or an anonymous principal, on every answer written once the principal is resolved, a replay, the guard's refusal and `account_mismatch` included, whatever a handler set. A sign-in or sign-out answer names the account it leaves signed in. An answer of a row with `x-admitted-by` carries it once the adapter has found the session or the key. A `Public` row reads no account, so its other answers carry none, and the client keeps the hint it last read; so does an answer written before the principal is resolved (the client floor, routing, the cross-origin check) and an `accounts_unavailable` the guard answers at admission.

### Request bodies

A row takes no request body, a JSON body or a bytes body of the media types its operation's `requestBody` lists. A bytes body is required\: an empty one answers `bad_body` (400) before the handler runs. One sent as another media type, or with two `Content-Type` field lines, answers `unsupported_media_type` (415); one declaring a length over the row's cap answers `body_too_large` (413) before the handler runs, and one that passes the cap while the handler reads it `upload_over_cap` (413, which may have run).

A JSON body is sent with `Content-Type: application/json` (a charset, if given, is `utf-8`); anything else answers `unsupported_media_type` (415). It must be one JSON value of UTF-8 text naming no member twice ([RFC 8259](https://www.rfc-editor.org/rfc/rfc8259) sections 4 and 8\: an unpaired surrogate escape is refused too), else `bad_body`; a Unicode noncharacter, literal or escaped, is admitted as sent. It is then decoded into the row's type, which admits no member the type does not declare, and a refusal there answers `invalid_body` (400). No answer repeats a name the sender made up\: an unknown member answers `unknown` at the object that holds it, and the `message` lists up to 20 of the names one such object takes, the body itself before any object in it, and an entry of a map under a key the server did not understand is named by its place in the body, `labels[#3]` for the third. A path value outside its type answers `invalid_path` (404). A query that breaks its row's types answers `bad_query` (400). An unknown parameter is not repeated either\: the `message` lists the ones the row takes. Its `fields` hold at most 100 entries, one for each refused parameter or item whose path the envelope can carry, and fewer when the envelope's byte bound needs it. On a row that declares a query, a query string that does not parse answers `bad_query` with no `fields`.

### Pages

A List row's query takes `cursor` (at most 1,416 bytes) and `limit` (1 to 200, 50 when absent). Its answer is\:

```json
{"items": [{"id": "j1"}, {"id": "j2"}], "offset": 2, "total": 5, "next_cursor": "...", "prev_cursor": "..."}
```

`offset` is the count of items before the page's first and `total` the count matching the query at this read, at most 999,999,999,999,999. `prev_cursor` is absent exactly when `offset` is 0, and `next_cursor` exactly when the page ends at `total`. A `prev_cursor` answers the `limit` items before the page in list order, or the first page when fewer precede it. The server refuses, as `internal_error`, a page that breaks these rules, a page holding more items than the request's `limit`, and a page with no items that names a `next_cursor`, which a client following cursors would read forever.

A cursor is a [go/sealed](https://github.com/cplieger/go/tree/dev/core/sealed) value that expires in 24 hours\: its payload is a direction byte and a position of at most 1,024 bytes, so a cursor is at most `sealed.ExpiringLen(1 + 1,024)`, 1,416 bytes. Its purpose binds it to the row's name and the route the API registers it at (its method and full path, including any prefix the row is served under), the values of the row's path wildcards as routed, the query parameters other than the page's and `counts` as `url.ParseQuery` gives them, before they convert to the row's fields (a declared set sorted, its repeats dropped) and the request headers the row declares as received, on a row that is not `Public` the owner `WithCursorOwner` names for the principal, so only a principal it names the same owner for opens it, and the SHA-256 of the bind\: a value of the structure the handler walks, such as the generation of the table or index it pages, or nil, so a cursor opens only while the bind has the value it was sealed under. A cursor that does not open, being invalid, longer than 1,416 bytes, expired or sealed for other bindings, answers `cursor_invalid`, and the client drops the cursor and reads the list again from its first page\: the same cursor sent again is refused again while its cause holds. Cursors also stop opening after a key rotation, and at a restart when the server keeps no key ([`WithSealer`](https://pkg.go.dev/github.com/cplieger/go/httpwire#WithSealer)). A sealer that holds no key, such as the `Sealer` of a key file not yet created or already closed, answers a list read whose path, query and headers pass their checks `sealing_key_unavailable` (503) before its handler runs and before the cursor's length is checked. When the key is lost after that check, [`OpenCursor`](https://pkg.go.dev/github.com/cplieger/go/httpwire#Call.OpenCursor) answers it to a read that sent a cursor. The client retries with the same cursor after the wait; the code is `no_effect` and `pre_lookup`, and every `List` row's union holds it. No other row holds it. A key lost once the cursor is open, or on a read that sent none, makes `SealNext` and `SealPrev` return an error. A handler that returns it answers `internal_error` unless the server maps that error. A handler that answers a success without opening the cursor its request sent, or a `cursor_invalid` or `sealing_key_unavailable` that `OpenCursor` did not issue, answers `internal_error`.

[`Seal`](https://pkg.go.dev/github.com/cplieger/go/httpwire#Seal) and [`Open`](https://pkg.go.dev/github.com/cplieger/go/httpwire#Open) use the same sealer for a handle bound to one purpose and one credential, which opens until the ttl `Seal` was given.

### Searching, sorting and counting a list

Every list that can be searched, sorted or counted takes the same query parameters. Each operation names those that it has.

- **`q`** is what a person types, 1 to 256 bytes. Each word of it has to stand somewhere in the fields that `x-searches` names, as a part of a word too, in any order. Case, accents and apostrophes make no difference\: `pokemon` finds "Pokémon", and `oceans` finds "Ocean's". What stands in double quotes is one piece\: `"no restarts" january`. An operation without `x-searches` says in its description how it finds.
- **`sort`** is the name of an order. It goes up, and with `-` in front of it down\: `title` is A to Z, `-updated` is the newest first. Without it a list has the first order that the parameter lists. `match` has the best hits of `q` first. A list that has it takes it on its own while there is a `q`, and without one it is the first other order.
- **A filter** that takes several values has its name repeated\: `state=open&state=merged` finds both. Yes and no are `true` and `false`, and a filter that is left out filters nothing.
- **From and to** end in `_from` and `_to`, and both include the value they name\: `updated_from=2026-12-28T00:00:00Z`.
- **`counts=true`** asks for the numbers behind the filters. `counts.state.open` is how many rows there would be with `state=open` in place of the filter `state` that was sent, while everything else stays. Of a filter with more than 100 values the most frequent are counted, and `counts_more` names it. The numbers of one filter need not add up to `total`, since a row can have several values. A client that wants the numbers alone sends `limit=1`.

A cursor belongs to its `q`, `sort` and filters. With others it answers `cursor_invalid`, so a client that changes one of them reads from the first page. `counts` can differ between two pages.

### Tags and If-Match

An `IfMatch` row takes one `If-Match` header holding one quoted tag\: missing is `if_match_required` (428), malformed `if_match_invalid`, another tag `stale_version` (412).

Every write that lands gives a new tag, also a write that changes nothing, and no two states ever have one tag\: not after a value was changed back, not when a new thing takes the name of a removed one, and not after an older file is restored. Tags drawn at random do that by themselves. A counter in the file gives its numbers out a second time after a restore, so its tags carry a random part that each start of the app draws anew for the tags it gives. A restart leaves the tags that are there as they are.

A tag is the store's own text, opaque to httpwire\: any run of visible ASCII other than `"` (an RFC 9110 section 8.8.3 strong entity-tag's characters, obs-text left out), sent inside `If-Match`'s quotes and answered in a read's `tag` field. httpwire hands an `IfMatch` row's handler the text inside the quotes, and the handler answers `stale_version` unless it equals the store's current tag byte for byte. A write that a client sends again after a lost answer names the tag of its first sending. The handler knows it by `httpwire.Attempt`, runs nothing, and answers a success with the tag that the thing has now.

### Sending a write again

A connection can break after the server ran a write and before its answer arrives, so the client does not know whether the write happened. `x-resend` on each operation that writes says in `by` how a client sends the write again on its own\:

- `key`\: the operation takes an `Idempotency-Key`. The client sends the request again with the same key until half of the window in `x-idempotency` has passed.
- `tag`\: the operation is a `PUT` or a `DELETE` under `If-Match` that takes JSON or no body and asks for a sign-in or a key. The client sends the request again with the same tag for up to 2 minutes.
- `never`\: the client does not send the write again on its own.

The time counts from the first sending. Every sending is the same request\: the same path, query, `Wire-Version` and headers of the operation, the same bytes of the body, and the same key or tag. It comes from the same sign-in or API key, whose cookie or secret may have been renewed in between. The client waits 1 second before the second sending and doubles the wait each time. Where an answer gives a longer `retry_after_ms`, it waits that long. It looks at the time right before each sending, and a wait that would last longer than the time that is left ends the write. A computer that slept can have two clocks that disagree, so the client goes by the one that says more time has passed.

The server runs such a write at most once. A repeat gets a success as the first sending did\: under a key the kept answer, under a tag one with the tag that the thing has now. A `DELETE` that is sent again under its tag gets the code in `gone`. The server knows a repeat under a tag only while no later write changed the thing\: after one, it answers `stale_version`.

What came back says what the client does next with a write of `key` or `tag`\:

- No answer within the client's own limit, such as 30 seconds, an answer that breaks off, a 502, 503 or 504 that is no error envelope, or `outcome_unknown`\: it sends the write again.
- `idempotency_in_flight`, `store_unavailable`, or a 429 or 503 whose code has both `no_effect` and `pre_lookup`\: it sends the write again. These are about the server at this moment. A refusal of the app's own, such as a full queue, is an answer and ends the write.
- A success that the operation declares\: the write is done.
- The code that `x-resend` names in `gone`, on a `DELETE` that was sent before\: the thing is not there, so the write is done. On the first sending it is a refusal as any other.
- Any other refusal ends the write, and the client shows what it names. `action_unresolved` is one\: it names an act that is still going on.
- Anything else ends the write too, such as a redirect or a web page that a proxy sent. The client follows no redirect.

A write that ended without a success, or whose time is over, did nothing only if every sending got a refusal with `no_effect` other than `idempotency_in_flight`. The client then shows the last one. In every other case the write may have run\: the client says so, and reads what is there now. The same holds for a write of `never` after its one sending.

### Streams and live lists

A `Stream` row answers `text/event-stream`, the [server-sent events](https://html.spec.whatwg.org/multipage/server-sent-events.html) format. Its operation's 200 lists each event it sends under `x-events`, with the event's name and the schema of its `data`, one JSON value. httpwire does not write or check an event\: the server's publisher keeps each event's `data` within its schema's bounds and writes its sets sorted by wire text, repeats dropped.

A page learns that a list changed by the list's version. Every 2xx, 404 and 410 of a read that names lists (`x-changes`) carries `List-Version`, an [RFC 9651](https://www.rfc-editor.org/rfc/rfc9651) dictionary with the version of each, such as `tasks="7KQ2M9XW4RTB.41"`, taken before the rows were read. `lists.live` says at which version each list the client asks for is\: when the stream opens, after each change, and at least every 15 seconds. `lists.now` answers the same once. A client compares the two versions, and reads the list again when they differ. The part of a version before the first dot names the run of the server. When a read has another one than the last word of the stream, that stream leads to a server that is gone, and the client opens a new one. A version says nothing else, and the higher of two is not the newer one. A list missing from what they say may not be read by the caller.

### Caching, waits and HTTP versions

Every answer carries `Cache-Control: no-store`, refusals, replays and bodiless answers included, whatever a handler set; a stream its producer writes carries `Cache-Control: no-store, no-transform`, so no compliant proxy transforms its events; one may still buffer them.

A refusal that carries a wait carries `Retry-After` in whole seconds, rounded up; the envelope's `retry_after_ms` gives the wait in milliseconds, rounded up. Every 429 has one. A `Retry-After` set in front of the server's writer, such as by a listener-wide rate limiter, can come with no `retry_after_ms`. The server's guide, [Answers and errors](https://github.com/cplieger/go/blob/dev/httpwire/docs/binder.md#answers-and-errors), says when a refusal carries a wait.

A row may also take request headers of its own, each an `in: header` parameter of its operation. A header name matches in any case. Each takes one value, and a required one missing, one sent twice, or a value outside its schema answers `bad_header` (400) with no `fields`, since a header name is never a field path. A header the server's sign-in check reads is an `in: header` parameter too, and that check refuses it with a code of its own in the operation's `x-error-codes`. Where only some callers send it, `x-principal-kinds` names them\: a sign-in session, an API key, or both. No row takes `Wire-Version`, `Wire-Passive`, `Account-Expect`, `X-Request-Id`, `Idempotency-Key`, `If-Match`, `If-None-Match`, a credential, body framing or connection header, or `Client-Version` as its own.

A client sends `Wire-Passive: ?1` on a read it starts on its own, such as reading a list again because it changed, so the server counts the read as a poll, not as the person's activity. The first read when a view opens and a read the person asks for carry none. Only `?1` marks a read passive; the app's guard decides what counts as activity. Every row accepts it, and it changes nothing in the answer.

A `Raw` row answers over HTTP/1.1 or HTTP/2 only\: an HTTP/1.0 request to one answers `http11_required` (426, `no_effect` and `pre_lookup`) with `Upgrade: HTTP/1.1` and `Connection: Upgrade, close`, since HTTP/1.0 reads a closed connection as the answer's end and a cut download would read as whole. Every other row serves HTTP/1.0.

### How the TypeScript client reads an answer

`clientRequest` answers by the first of these rules that applies, and a failure is returned, never thrown.

#### Rule 1

`invalid`, with nothing sent\: an `undefined` spec; a spec whose method and path, as URL parsing resolves it with its dot segments, do not match its `route` (a HEAD matches its GET row's route, each `{name}` one non-empty segment, the path on the page's origin without userinfo); an `answers` status outside 2xx, `ifNoneMatch` on a method other than GET, a header `Headers` refuses, one named twice in any case, or one the transport sets; `replay` on a GET or HEAD, beside `setsAccount` or `ifNoneMatch`, or with a bytes body or answer; a `wire` that is not 16 lowercase hex digits; and an `opts.expect` that is no sf-string.

#### Rule 2

`network`, `timeout`, `cancelled`\: `network` and `timeout` mean no answer arrived; `cancelled` is the caller's signal firing, or an answer discarded because the signed-in account changed during the call (any answer to a read, or a write's 2xx or 3xx). `sent` is false only when the signal or the timeout had already fired before `fetch` was called; on a write, `sent: true` leaves the outcome unknown.

#### Rule 3

A redirect, either the browser's opaque one (the status-0 answer with no headers that is all `redirect: "manual"` lets a script see) or the 301, 302, 303, 307 or 308 itself in a runtime that does not filter it, such as Node\: `unexpected`, status 0.

#### Rule 4

Authority, before any success, 304 or envelope. Rules 5 to 7 read only an answer carrying a well-formed `Wire-Version`, which on a write must equal the spec's `wire` it sent. An answer with none, a malformed one, two combined (`a, b`), or on a write one other than the spec's `wire`, is `unexpected` with its status, a 304 or an envelope included. The one exception is a write's JSON 409 under another well-formed version whose envelope's code is `wire_mismatch`\: the binder answers it before any handler under every version, so it is `http` and the write ran nothing. A well-formed other version on a GET or HEAD is accepted and tells the page a new API version is out. The listener's own refusals in front of the API, such as `non_canonical_path` or `host_not_allowed`, carry the API's version when the app builds its writers with httpwire's `api.Responder()`, so they read as `http` like a row's own.

#### Rule 5

304 to a spec carrying `ifNoneMatch` (sent as `If-None-Match`)\: `{ok: true, status: 304, notModified: true, headers}`, before any success check or body read. A 304 to any other spec is `decode`.

#### Rule 6

A 2xx in `spec.answers`\: its body is decoded with `decode(body, response.status)`, read as `answers` declares for that status\: a `Blob` for `bytes`, the parsed JSON for `json`, `undefined` for `none`, which must be empty. A `types` entry carries no parameters, and the transport compares a media type by type and subtype alone. JSON is read as UTF-8 with a fatal decoder and refused when it names a member twice or holds a number token that rounds onto an integer it does not spell (`9007199254740993`). A wrong media type or a `decode` that throws is `decode`.

#### Rule 7

A 4xx or 5xx envelope\: `http` when `spec.codes` lists its code and `refused` otherwise, keeping its status, code and envelope. An `http` result also carries the envelope's `upstream` and `detail` when the envelope has them, and never invents one it lacks.

#### Rule 8

Any other 4xx or 5xx\: `unexpected`, with its status.

#### Rule 9

Anything else, such as an undeclared 2xx or a 300\: `decode`.

#### Body reads that fail

A body read that fails after the headers, under rule 6 or 7, is `truncated`, or `cancelled` or `timeout` when the caller's signal or the timeout aborted it.

## Area `auth`

Signing in and out, one's own account, and the people and API keys of the app.

### `GET /api/auth/activity` auth.activity

Answers a page of what happened on the account, and the tries to sign in that failed

Answers a page of what happened on the account, and the tries to sign in that failed.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

Parameters of auth.activity

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `kind` | query | no | array of string | `0` to `128` items; one name=value per element | |
| `sort` | query | no | [`LogOrder`](#shape-logorder) | | |
| `seq_from` | query | no | integer | `1` to `9007199254740991` | |
| `seq_to` | query | no | integer | `1` to `9007199254740991` | |
| `limit` | query | no | integer | `1` to `500` | |

Answers of auth.activity

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`ActivityView`](#shape-activityview) |

Reasons of auth.activity

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie` |
| `bad_query` | `log_kind`, `log_limit`, `log_range` |

Errors of auth.activity

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_query`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/address/begin` auth.address.begin

Sends six digits to the address the signed-in account wants to have, or confirms with them the one it has; without mail the new address is the account's at once

Sends six digits to the address the signed-in account wants to have, or confirms with them the one it has; without mail the new address is the account's at once.

Access\: a signed-in session, after a recent step-up, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`AddressRequest`](#shape-addressrequest)

Parameters of auth.address.begin

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.address.begin

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`MeResponse`](#shape-meresponse) |

Reasons of auth.address.begin

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `auth_username_invalid` | `disallowed_character`, `empty`, `not_an_address`, `too_long` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.address.begin

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_username_invalid`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`auth_sso_only`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`auth_username_taken`](#errors), [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`mail_busy`](#errors), [`accounts_unavailable`](#errors) |

### `POST /api/auth/address/finish` auth.address.finish

Takes the six digits and gives the signed-in account the address they were sent to, confirmed

Takes the six digits and gives the signed-in account the address they were sent to, confirmed.

Access\: a signed-in session, after a recent step-up, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`AddressCodeRequest`](#shape-addresscoderequest)

Parameters of auth.address.finish

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.address.finish

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`MeResponse`](#shape-meresponse) |

Reasons of auth.address.finish

| Code | Reasons |
| --- | --- |
| `auth_code_invalid` | `code_expired`, `code_invalid` |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.address.finish

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_code_invalid`](#errors), [`auth_cross_origin`](#errors), [`auth_sso_only`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`auth_username_taken`](#errors), [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `GET /api/auth/apikeys` auth.apikeys

Lists the account's API keys, which a person needs no permission for and an API key needs api\_keys for

Lists the account's API keys, which a person needs no permission for and an API key needs api\_keys for.

Access\: an API key with scope `api_keys`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `api_keys` or `key` (HTTP bearer) with scope `api_keys`

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

Answers of auth.apikeys

| Status | Answer |
| --- | --- |
| 200 OK | JSON array of [`KeyView`](#shape-keyview) or null |

Reasons of auth.apikeys

| Code | Reasons |
| --- | --- |
| `auth_forbidden` | `key_not_current`, and reasons not listed here |
| `auth_session_expired` | `old_cookie` |

Errors of auth.apikeys

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/apikeys` auth.apikeys.create

Creates an API key and answers its secret once

Creates an API key and answers its secret once.

Access\: an API key with scope `api_keys`, after a recent full sign-in

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `api_keys` or `key` (HTTP bearer) with scope `api_keys`

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`NewKeyRequest`](#shape-newkeyrequest)

Parameters of auth.apikeys.create

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.apikeys.create

| Status | Answer |
| --- | --- |
| 201 Created | JSON [`KeyCreatedResponse`](#shape-keycreatedresponse) |

Reasons of auth.apikeys.create

| Code | Reasons |
| --- | --- |
| `auth_forbidden` | `expiry_after_parent`, `key_not_current`, `key_retiring`, `lineage_too_deep`, `other_user`, `right_not_held`, `target_not_eligible`, and reasons not listed here |
| `auth_recent_auth_required` | `full_sign_in` |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `expiry_invalid`, `label_disallowed_character`, `label_empty`, `label_too_long`, `no_rights`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.apikeys.create

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_unknown_right`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`auth_key_label_taken`](#errors), [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `DELETE /api/auth/apikeys/{id}` auth.apikeys.delete

Revokes one of the account's API keys, which a person needs no permission for and an API key needs api\_keys for

Revokes one of the account's API keys, which a person needs no permission for and an API key needs api\_keys for.

Access\: an API key with scope `api_keys`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `api_keys` or `key` (HTTP bearer) with scope `api_keys`

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of auth.apikeys.delete

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | integer | `1` to `9007199254740991` | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.apikeys.delete

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.apikeys.delete

| Code | Reasons |
| --- | --- |
| `auth_forbidden` | `key_not_current`, and reasons not listed here |
| `auth_session_expired` | `old_cookie`, `session_gone` |

Errors of auth.apikeys.delete

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/apikeys/{id}/pause` auth.apikeys.pause

Switches one of the account's API keys off, with every key below it, until it is resumed

Switches one of the account's API keys off, with every key below it, until it is resumed.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of auth.apikeys.pause

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | integer | `1` to `9007199254740991` | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.apikeys.pause

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.apikeys.pause

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie`, `session_gone` |

Errors of auth.apikeys.pause

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/apikeys/{id}/rename` auth.apikeys.rename

Renames one of the account's API keys, which a person needs no permission for and an API key needs api\_keys for

Renames one of the account's API keys, which a person needs no permission for and an API key needs api\_keys for.

Access\: an API key with scope `api_keys`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `api_keys` or `key` (HTTP bearer) with scope `api_keys`

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`NameRequest`](#shape-namerequest)

Parameters of auth.apikeys.rename

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | integer | `1` to `9007199254740991` | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.apikeys.rename

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.apikeys.rename

| Code | Reasons |
| --- | --- |
| `auth_forbidden` | `key_not_current`, and reasons not listed here |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `label_disallowed_character`, `label_empty`, `label_too_long`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.apikeys.rename

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`auth_key_label_taken`](#errors), [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/apikeys/{id}/resume` auth.apikeys.resume

Switches a paused API key on again, with the keys below it that were off for its sake

Switches a paused API key on again, with the keys below it that were off for its sake.

Access\: a signed-in session, after a recent full sign-in, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of auth.apikeys.resume

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | integer | `1` to `9007199254740991` | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.apikeys.resume

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.apikeys.resume

| Code | Reasons |
| --- | --- |
| `auth_forbidden` | , and reasons not listed here |
| `auth_recent_auth_required` | `full_sign_in` |
| `auth_session_expired` | `old_cookie`, `session_gone` |

Errors of auth.apikeys.resume

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/apikeys/{id}/rights` auth.apikeys.rights

Changes what one of the account's API keys may do, without a new secret

Changes what one of the account's API keys may do, without a new secret.

Access\: a signed-in session, after a recent full sign-in, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`KeyRightsRequest`](#shape-keyrightsrequest)

Parameters of auth.apikeys.rights

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | integer | `1` to `9007199254740991` | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.apikeys.rights

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.apikeys.rights

| Code | Reasons |
| --- | --- |
| `auth_forbidden` | `right_not_held`, and reasons not listed here |
| `auth_recent_auth_required` | `full_sign_in` |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `no_rights`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.apikeys.rights

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_unknown_right`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/apikeys/{id}/rotate` auth.apikeys.rotate

Replaces an API key's secret and answers the new one once

Replaces an API key's secret and answers the new one once.

Access\: a signed-in session, after a recent full sign-in, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of auth.apikeys.rotate

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | integer | `1` to `9007199254740991` | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.apikeys.rotate

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`KeyCreatedResponse`](#shape-keycreatedresponse) |

Reasons of auth.apikeys.rotate

| Code | Reasons |
| --- | --- |
| `auth_forbidden` | `key_expired`, and reasons not listed here |
| `auth_recent_auth_required` | `full_sign_in` |
| `auth_session_expired` | `old_cookie`, `session_gone` |

Errors of auth.apikeys.rotate

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `GET /api/auth/apikeys/self` auth.apikeys.self

Answers the API key the request came with\: what it may do and when it ends

Answers the API key the request came with\: what it may do and when it ends.

Access\: an API key

Credentials\: `key` (HTTP bearer)

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

Answers of auth.apikeys.self

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`KeyView`](#shape-keyview) |

Reasons of auth.apikeys.self

| Code | Reasons |
| --- | --- |
| `auth_https_required` | `key_manages` |
| `auth_session_expired` | `old_cookie` |

Errors of auth.apikeys.self

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_key_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `GET /api/auth/browsers` auth.browsers

Lists the browsers the account knows, since the person has signed in on them

Lists the browsers the account knows, since the person has signed in on them.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

Answers of auth.browsers

| Status | Answer |
| --- | --- |
| 200 OK | JSON array of [`BrowserView`](#shape-browserview) or null |

Reasons of auth.browsers

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie` |

Errors of auth.browsers

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `DELETE /api/auth/browsers/{id}` auth.browsers.delete

Forgets one of the account's browsers and ends its sessions

Forgets one of the account's browsers and ends its sessions.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of auth.browsers.delete

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | string | exactly `32` bytes | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.browsers.delete

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.browsers.delete

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie`, `session_gone` |

Errors of auth.browsers.delete

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/browsers/forget-others` auth.browsers.forget\_others

Ends every session of the account but the current one, and forgets every browser but its own

Ends every session of the account but the current one, and forgets every browser but its own.

Access\: a signed-in session, after a recent step-up, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of auth.browsers.forget\_others

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.browsers.forget\_others

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.browsers.forget\_others

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie`, `session_gone` |

Errors of auth.browsers.forget\_others

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/login/code` auth.login.code

Completes a pending sign-in with an authenticator app code or, after a temporary password or a link by mail, answers the step that sets a new credential

Completes a pending sign-in with an authenticator app code or, after a temporary password or a link by mail, answers the step that sets a new credential.

Access\: public\: no credential

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`CodeRequest`](#shape-coderequest)

Parameters of auth.login.code

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `X-Auth-Trusted-Device` | header | no | boolean | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.login.code

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`SignInOutcome`](#shape-signinoutcome) |

Reasons of auth.login.code

| Code | Reasons |
| --- | --- |
| `auth_code_invalid` | `code_invalid`, `code_reused`, `method_locked` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.login.code

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_code_invalid`](#errors), [`auth_totp_disabled`](#errors), [`auth_token_invalid`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors), [`auth_second_factor_unavailable`](#errors) |

### `POST /api/auth/login/link` auth.login.link

Opens a link for a new password and answers the step that asks for the second factor or for the new password; the old one stays in force until the last step

Opens a link for a new password and answers the step that asks for the second factor or for the new password; the old one stays in force until the last step.

Access\: public\: no credential

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`TokenRequest`](#shape-tokenrequest)

Parameters of auth.login.link

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.login.link

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`SignInOutcome`](#shape-signinoutcome) |

Reasons of auth.login.link

| Code | Reasons |
| --- | --- |
| `auth_forbidden` | `no_usable_method` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `bad_query` | `token_in_query` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.login.link

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`bad_query`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_token_invalid`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/login/passkey/begin` auth.login.passkey.begin

Starts a passkey sign-in, unless the request's Origin header names another page

Starts a passkey sign-in, unless the request's Origin header names another page.

Access\: public\: no credential

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of auth.login.passkey.begin

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.login.passkey.begin

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`CeremonyResponse`](#shape-ceremonyresponse) |

Reasons of auth.login.passkey.begin

| Code | Reasons |
| --- | --- |
| `auth_origin_refused` | `host_not_covered`, `insecure_scheme`, `ip_host`, `no_origin`, `not_allowlisted` |

Errors of auth.login.passkey.begin

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`auth_passkeys_unavailable`](#errors), [`auth_origin_refused`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/login/passkey/finish` auth.login.passkey.finish

Finishes a passkey sign-in and answers the session

Finishes a passkey sign-in and answers the session.

Access\: public\: no credential

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`AuthenticationResponseJSON`](#shape-authenticationresponsejson)

Parameters of auth.login.passkey.finish

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `X-Auth-Ceremony` | header | yes | string | `1` to `4096` bytes; pattern `"^[\\x20-\\x7E]*$"` | |
| `X-Auth-Trusted-Device` | header | no | boolean | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.login.passkey.finish

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`PasskeySignedInResponse`](#shape-passkeysignedinresponse) |

Reasons of auth.login.passkey.finish

| Code | Reasons |
| --- | --- |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body` |
| `unsupported_media_type` | `content_type` |

Errors of auth.login.passkey.finish

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_passkeys_unavailable`](#errors), [`auth_ceremony_invalid`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_invalid_credentials`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`auth_unknown_credential`](#errors), [`auth_assertion_failed`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/login/password` auth.login.password

Signs in with a password and answers a session or a pending sign-in

Signs in with a password and answers a session or a pending sign-in.

Access\: public\: no credential

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`LoginRequest`](#shape-loginrequest)

Parameters of auth.login.password

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `X-Auth-Trusted-Device` | header | no | boolean | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.login.password

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`SignInOutcome`](#shape-signinoutcome) |

Reasons of auth.login.password

| Code | Reasons |
| --- | --- |
| `auth_forbidden` | `no_usable_method` |
| `auth_second_factor_required` | `enrol_needs_known_device` |
| `auth_username_invalid` | `disallowed_character`, `empty`, `too_long` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.login.password

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_username_invalid`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_invalid_credentials`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_task_required`](#errors), [`auth_second_factor_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`auth_busy`](#errors), [`accounts_unavailable`](#errors) |

### `POST /api/auth/login/recovery-code` auth.login.recovery\_code

Checks a recovery code on a pending sign-in and answers the next step\: enrolling a new second factor or, after a temporary password or a link by mail, setting a new credential

Checks a recovery code on a pending sign-in and answers the next step\: enrolling a new second factor or, after a temporary password or a link by mail, setting a new credential.

Access\: public\: no credential

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`CodeRequest`](#shape-coderequest)

Parameters of auth.login.recovery\_code

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.login.recovery\_code

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`SignInOutcome`](#shape-signinoutcome) |

Reasons of auth.login.recovery\_code

| Code | Reasons |
| --- | --- |
| `auth_code_invalid` | `code_invalid`, `method_locked` |
| `auth_forbidden` | `no_usable_method` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.login.recovery\_code

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_code_invalid`](#errors), [`auth_token_invalid`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`auth_busy`](#errors), [`accounts_unavailable`](#errors) |

### `POST /api/auth/login/second-passkey/begin` auth.login.second\_passkey.begin

Starts the passkey assertion that completes a pending sign-in, unless the request's Origin header names another page

Starts the passkey assertion that completes a pending sign-in, unless the request's Origin header names another page.

Access\: public\: no credential

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`TicketRequest`](#shape-ticketrequest)

Parameters of auth.login.second\_passkey.begin

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.login.second\_passkey.begin

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`CeremonyResponse`](#shape-ceremonyresponse) |

Reasons of auth.login.second\_passkey.begin

| Code | Reasons |
| --- | --- |
| `auth_origin_refused` | `host_not_covered`, `insecure_scheme`, `ip_host`, `no_origin`, `not_allowlisted` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.login.second\_passkey.begin

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_passkeys_unavailable`](#errors), [`auth_origin_refused`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_token_invalid`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/login/second-passkey/finish` auth.login.second\_passkey.finish

Finishes the passkey assertion that completes a pending sign-in or, after a temporary password or a link by mail, answers the step that sets a new credential

Finishes the passkey assertion that completes a pending sign-in or, after a temporary password or a link by mail, answers the step that sets a new credential.

Access\: public\: no credential

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`AuthenticationResponseJSON`](#shape-authenticationresponsejson)

Parameters of auth.login.second\_passkey.finish

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `X-Auth-Ceremony` | header | yes | string | `1` to `4096` bytes; pattern `"^[\\x20-\\x7E]*$"` | |
| `X-Auth-Trusted-Device` | header | no | boolean | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.login.second\_passkey.finish

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`PasskeyStepOutcome`](#shape-passkeystepoutcome) |

Reasons of auth.login.second\_passkey.finish

| Code | Reasons |
| --- | --- |
| `auth_forbidden` | `no_usable_method` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body` |
| `unsupported_media_type` | `content_type` |

Errors of auth.login.second\_passkey.finish

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_passkeys_unavailable`](#errors), [`auth_ceremony_invalid`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_token_invalid`](#errors), [`auth_cross_origin`](#errors), [`auth_unknown_credential`](#errors), [`auth_assertion_failed`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/login/set-passkey/begin` auth.login.set\_passkey.begin

Starts the passkey registration that replaces a temporary password, or the password a link by mail is for, unless the request's Origin header names another page

Starts the passkey registration that replaces a temporary password, or the password a link by mail is for, unless the request's Origin header names another page.

Access\: public\: no credential

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`SetPasskeyBeginRequest`](#shape-setpasskeybeginrequest)

Parameters of auth.login.set\_passkey.begin

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.login.set\_passkey.begin

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`CeremonyResponse`](#shape-ceremonyresponse) |

Reasons of auth.login.set\_passkey.begin

| Code | Reasons |
| --- | --- |
| `auth_origin_refused` | `host_not_covered`, `insecure_scheme`, `ip_host`, `no_origin`, `not_allowlisted` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.login.set\_passkey.begin

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_passkeys_unavailable`](#errors), [`auth_origin_refused`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_token_invalid`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/login/set-passkey/finish` auth.login.set\_passkey.finish

Finishes the passkey registration that replaces a temporary password, or the password a link by mail is for, and answers the credential set, with no session

Finishes the passkey registration that replaces a temporary password, or the password a link by mail is for, and answers the credential set, with no session.

Access\: public\: no credential

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`RegistrationResponseJSON`](#shape-registrationresponsejson)

Parameters of auth.login.set\_passkey.finish

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `X-Auth-Ceremony` | header | yes | string | `1` to `4096` bytes; pattern `"^[\\x20-\\x7E]*$"` | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.login.set\_passkey.finish

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`SignInOutcome`](#shape-signinoutcome) |

Reasons of auth.login.set\_passkey.finish

| Code | Reasons |
| --- | --- |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body` |
| `unsupported_media_type` | `content_type` |

Errors of auth.login.set\_passkey.finish

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_passkeys_unavailable`](#errors), [`auth_ceremony_invalid`](#errors), [`auth_not_discoverable`](#errors), [`auth_registration_failed`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_token_invalid`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`auth_duplicate_credential`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/login/set-password` auth.login.set\_password

Sets the password chosen after a temporary password or a link by mail and answers the credential set, with no session, or a pending sign-in

Sets the password chosen after a temporary password or a link by mail and answers the credential set, with no session, or a pending sign-in.

Access\: public\: no credential

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`SetPasswordRequest`](#shape-setpasswordrequest)

Parameters of auth.login.set\_password

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.login.set\_password

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`SignInOutcome`](#shape-signinoutcome) |

Reasons of auth.login.set\_password

| Code | Reasons |
| --- | --- |
| `auth_forbidden` | `no_usable_method` |
| `auth_password_rejected` | `breached`, `common`, `contains_forbidden_word`, `contains_username`, `is_temporary_password`, `too_long`, `too_short` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.login.set\_password

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_password_rejected`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_password_owner_only`](#errors), [`auth_token_invalid`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`auth_busy`](#errors), [`accounts_unavailable`](#errors), [`auth_breach_check_unavailable`](#errors) |

### `POST /api/auth/login/task` auth.login.task

Answers a task whose proof a password sign-in brings when it is asked for one; it names nobody, counts once, and is there only in an app that asks for such proofs

Answers a task whose proof a password sign-in brings when it is asked for one; it names nobody, counts once, and is there only in an app that asks for such proofs.

Access\: public\: no credential

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of auth.login.task

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.login.task

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`LoginTaskResponse`](#shape-logintaskresponse) |

Errors of auth.login.task

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`auth_busy`](#errors), [`accounts_unavailable`](#errors) |

### `POST /api/auth/logout` auth.logout

Ends the presented session and clears its cookie

Ends the presented session and clears its cookie.

Access\: public\: no credential

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of auth.logout

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.logout

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Errors of auth.logout

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `GET /api/auth/me` auth.me

Answers the signed-in account, its session and its sign-in methods

Answers the signed-in account, its session and its sign-in methods.

Access\: a signed-in session, a person's own session and never an API key, not counted as session activity

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

Answers of auth.me

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`MeResponse`](#shape-meresponse) |

Reasons of auth.me

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie`, `session_gone` |

Errors of auth.me

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `GET /api/auth/passkeys` auth.passkeys

Lists the account's passkeys

Lists the account's passkeys.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

Answers of auth.passkeys

| Status | Answer |
| --- | --- |
| 200 OK | JSON array of [`PasskeyView`](#shape-passkeyview) or null |

Reasons of auth.passkeys

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie`, `session_gone` |

Errors of auth.passkeys

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/passkeys/begin` auth.passkeys.begin

Starts registering a new passkey on the account, unless the request's Origin header names another page

Starts registering a new passkey on the account, unless the request's Origin header names another page.

Access\: a signed-in session, after a recent step-up, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`SecondFactorProof`](#shape-secondfactorproof)

Parameters of auth.passkeys.begin

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.passkeys.begin

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`CeremonyResponse`](#shape-ceremonyresponse) |

Reasons of auth.passkeys.begin

| Code | Reasons |
| --- | --- |
| `auth_code_invalid` | `code_invalid`, `code_reused`, `method_locked` |
| `auth_origin_refused` | `host_not_covered`, `insecure_scheme`, `ip_host`, `no_origin`, `not_allowlisted` |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `second_factor_proof_required`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.passkeys.begin

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_passkeys_unavailable`](#errors), [`auth_origin_refused`](#errors), [`auth_ceremony_invalid`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_code_invalid`](#errors), [`auth_totp_disabled`](#errors), [`auth_cross_origin`](#errors), [`auth_unknown_credential`](#errors), [`auth_assertion_failed`](#errors), [`auth_sso_only`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors), [`auth_second_factor_unavailable`](#errors) |

### `POST /api/auth/passkeys/finish` auth.passkeys.finish

Finishes registering a passkey and answers it with any new recovery code

Finishes registering a passkey and answers it with any new recovery code.

Access\: a signed-in session, after a recent step-up, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`RegistrationResponseJSON`](#shape-registrationresponsejson)

Parameters of auth.passkeys.finish

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `X-Auth-Ceremony` | header | yes | string | `1` to `4096` bytes; pattern `"^[\\x20-\\x7E]*$"` | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.passkeys.finish

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`PasskeyRegisteredResponse`](#shape-passkeyregisteredresponse) |

Reasons of auth.passkeys.finish

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `second_factor_proof_required` |
| `unsupported_media_type` | `content_type` |

Errors of auth.passkeys.finish

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_passkeys_unavailable`](#errors), [`auth_ceremony_invalid`](#errors), [`auth_not_discoverable`](#errors), [`auth_registration_failed`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`auth_sso_only`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`auth_duplicate_credential`](#errors), [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`auth_busy`](#errors), [`accounts_unavailable`](#errors) |

### `POST /api/auth/passkeys/{id}/remove` auth.passkeys.remove

Removes one of the account's passkeys

Removes one of the account's passkeys.

Access\: a signed-in session, after a recent step-up, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`FactorRemovalRequest`](#shape-factorremovalrequest)

Parameters of auth.passkeys.remove

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | integer | `1` to `9007199254740991` | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.passkeys.remove

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.passkeys.remove

| Code | Reasons |
| --- | --- |
| `auth_code_invalid` | `code_invalid`, `code_reused`, `method_locked` |
| `auth_last_method` | `last_second_factor` |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `second_factor_proof_required`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.passkeys.remove

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_passkeys_unavailable`](#errors), [`auth_ceremony_invalid`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_code_invalid`](#errors), [`auth_totp_disabled`](#errors), [`auth_cross_origin`](#errors), [`auth_unknown_credential`](#errors), [`auth_assertion_failed`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`auth_last_method`](#errors), [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors), [`auth_second_factor_unavailable`](#errors) |

### `POST /api/auth/passkeys/{id}/rename` auth.passkeys.rename

Renames one of the account's passkeys

Renames one of the account's passkeys.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`NameRequest`](#shape-namerequest)

Parameters of auth.passkeys.rename

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | integer | `1` to `9007199254740991` | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.passkeys.rename

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.passkeys.rename

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `label_disallowed_character`, `label_too_long`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.passkeys.rename

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/password/forgot` auth.password.forgot

Sends a link for a new password by mail to the address, when an account has it that may use one; the answer is the same for every address

Sends a link for a new password by mail to the address, when an account has it that may use one; the answer is the same for every address.

Access\: public\: no credential

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`PasswordForgotRequest`](#shape-passwordforgotrequest)

Parameters of auth.password.forgot

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.password.forgot

| Status | Answer |
| --- | --- |
| 202 Accepted | no body |

Reasons of auth.password.forgot

| Code | Reasons |
| --- | --- |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.password.forgot

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/password/remove` auth.password.remove

Removes the account's password

Removes the account's password.

Access\: a signed-in session, after a recent step-up, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`PasswordRemoveRequest`](#shape-passwordremoverequest)

Parameters of auth.password.remove

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.password.remove

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.password.remove

| Code | Reasons |
| --- | --- |
| `auth_last_method` | `owner_needs_break_glass` |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.password.remove

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_invalid_credentials`](#errors), [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`auth_last_method`](#errors), [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`auth_busy`](#errors), [`accounts_unavailable`](#errors) |

### `POST /api/auth/password/set` auth.password.set

Sets or changes the account's password and answers any new recovery code

Sets or changes the account's password and answers any new recovery code.

Access\: a signed-in session, after a recent step-up, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`PasswordChangeRequest`](#shape-passwordchangerequest)

Parameters of auth.password.set

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.password.set

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`RecoveryCodeIssuedResponse`](#shape-recoverycodeissuedresponse) |

Reasons of auth.password.set

| Code | Reasons |
| --- | --- |
| `auth_password_rejected` | `breached`, `common`, `contains_forbidden_word`, `contains_username`, `too_long`, `too_short`, `unchanged` |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `current_password_required`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.password.set

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_password_rejected`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_invalid_credentials`](#errors), [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_password_owner_only`](#errors), [`auth_cross_origin`](#errors), [`auth_sso_only`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`auth_busy`](#errors), [`accounts_unavailable`](#errors), [`auth_breach_check_unavailable`](#errors) |

### `POST /api/auth/pending/passkey/begin` auth.pending.passkey.begin

Starts the passkey registration a pending sign-in enrols, unless the request's Origin header names another page

Starts the passkey registration a pending sign-in enrols, unless the request's Origin header names another page.

Access\: public\: no credential

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`TicketRequest`](#shape-ticketrequest)

Parameters of auth.pending.passkey.begin

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.pending.passkey.begin

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`CeremonyResponse`](#shape-ceremonyresponse) |

Reasons of auth.pending.passkey.begin

| Code | Reasons |
| --- | --- |
| `auth_origin_refused` | `host_not_covered`, `insecure_scheme`, `ip_host`, `no_origin`, `not_allowlisted` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.pending.passkey.begin

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_passkeys_unavailable`](#errors), [`auth_origin_refused`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_token_invalid`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/pending/passkey/finish` auth.pending.passkey.finish

Finishes a pending sign-in's passkey registration and signs in, or answers a temporary password's replacement set, with no session

Finishes a pending sign-in's passkey registration and signs in, or answers a temporary password's replacement set, with no session.

Access\: public\: no credential

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`RegistrationResponseJSON`](#shape-registrationresponsejson)

Parameters of auth.pending.passkey.finish

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `X-Auth-Ceremony` | header | yes | string | `1` to `4096` bytes; pattern `"^[\\x20-\\x7E]*$"` | |
| `X-Auth-Trusted-Device` | header | no | boolean | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.pending.passkey.finish

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`EnrolmentOutcome`](#shape-enrolmentoutcome) |

Reasons of auth.pending.passkey.finish

| Code | Reasons |
| --- | --- |
| `auth_forbidden` | `single_owner`, and reasons not listed here |
| `auth_registration_closed` | `full` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body` |
| `unsupported_media_type` | `content_type` |

Errors of auth.pending.passkey.finish

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_passkeys_unavailable`](#errors), [`auth_ceremony_invalid`](#errors), [`auth_not_discoverable`](#errors), [`auth_registration_failed`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_setup_token_required`](#errors), [`auth_registration_closed`](#errors), [`auth_token_invalid`](#errors), [`auth_cross_origin`](#errors), [`auth_sso_only`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`auth_username_taken`](#errors), [`auth_setup_complete`](#errors), [`auth_duplicate_credential`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`auth_busy`](#errors), [`accounts_unavailable`](#errors) |

### `POST /api/auth/pending/totp/begin` auth.pending.totp.begin

Draws an authenticator app secret for a pending sign-in to enrol

Draws an authenticator app secret for a pending sign-in to enrol.

Access\: public\: no credential

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`TicketRequest`](#shape-ticketrequest)

Parameters of auth.pending.totp.begin

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.pending.totp.begin

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`PendingTOTPBeginResponse`](#shape-pendingtotpbeginresponse) |

Reasons of auth.pending.totp.begin

| Code | Reasons |
| --- | --- |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.pending.totp.begin

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_totp_disabled`](#errors), [`auth_token_invalid`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/pending/totp/finish` auth.pending.totp.finish

Enrols a pending sign-in's authenticator app with its first code and signs in, or answers a temporary password's replacement set, with no session

Enrols a pending sign-in's authenticator app with its first code and signs in, or answers a temporary password's replacement set, with no session.

Access\: public\: no credential

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`CodeRequest`](#shape-coderequest)

Parameters of auth.pending.totp.finish

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `X-Auth-Trusted-Device` | header | no | boolean | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.pending.totp.finish

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`EnrolmentOutcome`](#shape-enrolmentoutcome) |

Reasons of auth.pending.totp.finish

| Code | Reasons |
| --- | --- |
| `auth_code_invalid` | `code_invalid` |
| `auth_forbidden` | `single_owner`, and reasons not listed here |
| `auth_registration_closed` | `full` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.pending.totp.finish

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_code_invalid`](#errors), [`auth_totp_disabled`](#errors), [`auth_setup_token_required`](#errors), [`auth_registration_closed`](#errors), [`auth_token_invalid`](#errors), [`auth_cross_origin`](#errors), [`auth_sso_only`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`auth_username_taken`](#errors), [`auth_setup_complete`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`auth_busy`](#errors), [`accounts_unavailable`](#errors) |

### `POST /api/auth/profile/set-display-name` auth.profile.set\_display\_name

Updates the signed-in account's profile

Updates the signed-in account's profile.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`ProfileRequest`](#shape-profilerequest)

Parameters of auth.profile.set\_display\_name

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.profile.set\_display\_name

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`MeResponse`](#shape-meresponse) |

Reasons of auth.profile.set\_display\_name

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `display_name_disallowed_character`, `display_name_too_long`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.profile.set\_display\_name

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/recovery-code` auth.recovery\_code

Replaces the account's recovery code after a second-factor proof

Replaces the account's recovery code after a second-factor proof.

Access\: a signed-in session, after a recent step-up, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`SecondFactorProof`](#shape-secondfactorproof)

Parameters of auth.recovery\_code

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.recovery\_code

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`RecoveryCodeResponse`](#shape-recoverycoderesponse) |

Reasons of auth.recovery\_code

| Code | Reasons |
| --- | --- |
| `auth_code_invalid` | `code_invalid`, `code_reused`, `method_locked` |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `second_factor_proof_required`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.recovery\_code

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_passkeys_unavailable`](#errors), [`auth_ceremony_invalid`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_code_invalid`](#errors), [`auth_totp_disabled`](#errors), [`auth_cross_origin`](#errors), [`auth_unknown_credential`](#errors), [`auth_assertion_failed`](#errors), [`auth_sso_only`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`auth_busy`](#errors), [`accounts_unavailable`](#errors), [`auth_second_factor_unavailable`](#errors) |

### `GET /api/auth/rights` auth.rights

Lists what people and API keys may do in this app, as a form shows it

Lists what people and API keys may do in this app, as a form shows it.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

Answers of auth.rights

| Status | Answer |
| --- | --- |
| 200 OK | JSON array of [`Right`](#shape-right) or null |

Reasons of auth.rights

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie` |

Errors of auth.rights

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `GET /api/auth/security-log` auth.security\_log

Answers a page of the security log

Answers a page of the security log.

Access\: an API key with scope `api_keys`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `api_keys` or `key` (HTTP bearer) with scope `api_keys`

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

Parameters of auth.security\_log

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `kind` | query | no | array of string | `0` to `128` items; one name=value per element | |
| `sort` | query | no | [`LogOrder`](#shape-logorder) | | |
| `user` | query | no | integer | `1` to `9007199254740991` | |
| `actor` | query | no | integer | `1` to `9007199254740991` | |
| `actor_key` | query | no | integer | `1` to `9007199254740991` | |
| `seq_from` | query | no | integer | `1` to `9007199254740991` | |
| `seq_to` | query | no | integer | `1` to `9007199254740991` | |
| `limit` | query | no | integer | `1` to `500` | |

Answers of auth.security\_log

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`SecurityLogView`](#shape-securitylogview) |

Reasons of auth.security\_log

| Code | Reasons |
| --- | --- |
| `auth_forbidden` | , and reasons not listed here |
| `auth_session_expired` | `old_cookie` |
| `bad_query` | `log_id`, `log_kind`, `log_limit`, `log_range` |

Errors of auth.security\_log

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_query`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/session/present` auth.session.present

Reports that a page of the current session is open in front of its person, which counts as a use of it

Reports that a page of the current session is open in front of its person, which counts as a use of it.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of auth.session.present

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.session.present

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.session.present

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie` |

Errors of auth.session.present

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/session/renew` auth.session.renew

Gives the current session another cookie once its own is an hour old, when the page of somebody using it asks

Gives the current session another cookie once its own is an hour old, when the page of somebody using it asks.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of auth.session.renew

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.session.renew

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`SessionRenewedResponse`](#shape-sessionrenewedresponse) |

Reasons of auth.session.renew

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie`, `session_gone` |

Errors of auth.session.renew

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `GET /api/auth/sessions` auth.sessions

Lists the account's sessions

Lists the account's sessions.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

Answers of auth.sessions

| Status | Answer |
| --- | --- |
| 200 OK | JSON array of [`SessionView`](#shape-sessionview) or null |

Reasons of auth.sessions

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie` |

Errors of auth.sessions

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `DELETE /api/auth/sessions/{id}` auth.sessions.delete

Ends one of the account's sessions

Ends one of the account's sessions.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of auth.sessions.delete

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | string | exactly `32` bytes | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.sessions.delete

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.sessions.delete

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie`, `session_gone` |

Errors of auth.sessions.delete

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/sessions/{id}/rename` auth.sessions.rename

Renames one of the account's sessions

Renames one of the account's sessions.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`NameRequest`](#shape-namerequest)

Parameters of auth.sessions.rename

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | string | exactly `32` bytes | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.sessions.rename

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.sessions.rename

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `label_disallowed_character`, `label_too_long`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.sessions.rename

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/sessions/revoke-others` auth.sessions.revoke\_others

Ends every session of the account but the current one

Ends every session of the account but the current one.

Access\: a signed-in session, after a recent step-up, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of auth.sessions.revoke\_others

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.sessions.revoke\_others

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.sessions.revoke\_others

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie`, `session_gone` |

Errors of auth.sessions.revoke\_others

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/setup/password` auth.setup.password

Creates the first account with a password and answers a session or a pending sign-in

Creates the first account with a password and answers a session or a pending sign-in.

Access\: public\: no credential

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`SetupPasswordRequest`](#shape-setuppasswordrequest)

Parameters of auth.setup.password

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `X-Auth-Trusted-Device` | header | no | boolean | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.setup.password

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`SignInOutcome`](#shape-signinoutcome) |

Reasons of auth.setup.password

| Code | Reasons |
| --- | --- |
| `auth_forbidden` | `no_usable_method`, and reasons not listed here |
| `auth_password_rejected` | `breached`, `common`, `contains_forbidden_word`, `contains_username`, `too_long`, `too_short` |
| `auth_username_invalid` | `disallowed_character`, `empty`, `not_an_address`, `too_long` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `bad_query` | `token_in_query` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.setup.password

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`bad_query`](#errors), [`auth_username_invalid`](#errors), [`auth_password_rejected`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_setup_token_required`](#errors), [`auth_token_invalid`](#errors), [`auth_cross_origin`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`auth_setup_complete`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`auth_busy`](#errors), [`accounts_unavailable`](#errors), [`auth_breach_check_unavailable`](#errors) |

### `GET /api/auth/state` auth.state

Answers what the sign-in screen offers\: setup, the sign-in methods and what needs HTTPS

Answers what the sign-in screen offers\: setup, the sign-in methods and what needs HTTPS.

Access\: public\: no credential

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

Answers of auth.state

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`StateResponse`](#shape-stateresponse) |

Errors of auth.state

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`auth_https_required`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/stepup/code` auth.stepup.code

Steps up the current session with an authenticator app code

Steps up the current session with an authenticator app code.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`StepUpCodeRequest`](#shape-stepupcoderequest)

Parameters of auth.stepup.code

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.stepup.code

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.stepup.code

| Code | Reasons |
| --- | --- |
| `auth_code_invalid` | `code_invalid`, `code_reused`, `method_locked` |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.stepup.code

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_code_invalid`](#errors), [`auth_totp_disabled`](#errors), [`auth_cross_origin`](#errors), [`auth_sso_only`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors), [`auth_second_factor_unavailable`](#errors) |

### `POST /api/auth/stepup/passkey/begin` auth.stepup.passkey.begin

Starts the passkey assertion that steps up the current session, unless the request's Origin header names another page

Starts the passkey assertion that steps up the current session, unless the request's Origin header names another page.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of auth.stepup.passkey.begin

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.stepup.passkey.begin

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`CeremonyResponse`](#shape-ceremonyresponse) |

Reasons of auth.stepup.passkey.begin

| Code | Reasons |
| --- | --- |
| `auth_origin_refused` | `host_not_covered`, `insecure_scheme`, `ip_host`, `no_origin`, `not_allowlisted` |
| `auth_session_expired` | `old_cookie`, `session_gone` |

Errors of auth.stepup.passkey.begin

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`auth_passkeys_unavailable`](#errors), [`auth_origin_refused`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`auth_sso_only`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/stepup/passkey/finish` auth.stepup.passkey.finish

Finishes the passkey assertion that steps up the current session

Finishes the passkey assertion that steps up the current session.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`AuthenticationResponseJSON`](#shape-authenticationresponsejson)

Parameters of auth.stepup.passkey.finish

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `X-Auth-Ceremony` | header | yes | string | `1` to `4096` bytes; pattern `"^[\\x20-\\x7E]*$"` | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.stepup.passkey.finish

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.stepup.passkey.finish

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body` |
| `unsupported_media_type` | `content_type` |

Errors of auth.stepup.passkey.finish

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_passkeys_unavailable`](#errors), [`auth_ceremony_invalid`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_cross_origin`](#errors), [`auth_unknown_credential`](#errors), [`auth_assertion_failed`](#errors), [`auth_sso_only`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/stepup/password` auth.stepup.password

Steps up the current session with the account's password, and a code of the authenticator app beside it for whoever has one

Steps up the current session with the account's password, and a code of the authenticator app beside it for whoever has one.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`PasswordRequest`](#shape-passwordrequest)

Parameters of auth.stepup.password

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.stepup.password

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.stepup.password

| Code | Reasons |
| --- | --- |
| `auth_code_invalid` | `code_invalid`, `code_reused`, `method_locked` |
| `auth_second_factor_required` | `second_factor_held` |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.stepup.password

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_invalid_credentials`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_password_owner_only`](#errors), [`auth_code_invalid`](#errors), [`auth_second_factor_required`](#errors), [`auth_totp_disabled`](#errors), [`auth_cross_origin`](#errors), [`auth_sso_only`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`auth_busy`](#errors), [`accounts_unavailable`](#errors), [`auth_second_factor_unavailable`](#errors) |

### `POST /api/auth/totp/begin` auth.totp.begin

Draws a new authenticator app secret for the account to enrol

Draws a new authenticator app secret for the account to enrol.

Access\: a signed-in session, after a recent step-up, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of auth.totp.begin

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.totp.begin

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`TOTPBeginResponse`](#shape-totpbeginresponse) |

Reasons of auth.totp.begin

| Code | Reasons |
| --- | --- |
| `auth_forbidden` | `totp_needs_password` |
| `auth_session_expired` | `old_cookie`, `session_gone` |

Errors of auth.totp.begin

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_totp_disabled`](#errors), [`auth_cross_origin`](#errors), [`auth_sso_only`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `POST /api/auth/totp/finish` auth.totp.finish

Enrols or replaces the account's authenticator app and answers any new recovery code

Enrols or replaces the account's authenticator app and answers any new recovery code.

Access\: a signed-in session, after a recent step-up, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Shown once\: the answer carries a secret shown once, which no later call answers again

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`TOTPFinishRequest`](#shape-totpfinishrequest)

Parameters of auth.totp.finish

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.totp.finish

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`RecoveryCodeIssuedResponse`](#shape-recoverycodeissuedresponse) |

Reasons of auth.totp.finish

| Code | Reasons |
| --- | --- |
| `auth_code_invalid` | `code_invalid`, `code_reused`, `current_code_invalid`, `method_locked` |
| `auth_forbidden` | `totp_needs_password` |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `second_factor_proof_required`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.totp.finish

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_code_invalid`](#errors), [`auth_totp_disabled`](#errors), [`auth_token_invalid`](#errors), [`auth_cross_origin`](#errors), [`auth_sso_only`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`auth_busy`](#errors), [`accounts_unavailable`](#errors), [`auth_second_factor_unavailable`](#errors) |

### `POST /api/auth/totp/remove` auth.totp.remove

Removes the account's authenticator app

Removes the account's authenticator app.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`FactorRemovalRequest`](#shape-factorremovalrequest)

Parameters of auth.totp.remove

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. The adapter access reads it where this row acts on the session or the API key of the request\: a write by a signed-in session must name its account, a key none, and another account is refused account\_mismatch. Where nobody is known yet, such as at a sign-in, it is ignored. |

Answers of auth.totp.remove

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of auth.totp.remove

| Code | Reasons |
| --- | --- |
| `auth_code_invalid` | `code_invalid`, `code_reused`, `method_locked` |
| `auth_last_method` | `last_second_factor`, `owner_needs_break_glass` |
| `auth_session_expired` | `old_cookie`, `session_gone` |
| `bad_body` | `body`, `malformed_json`, `trailing_data` |
| `invalid_body` | `body`, `second_factor_proof_required`, `unknown_field` |
| `unsupported_media_type` | `content_type` |

Errors of auth.totp.remove

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`bad_body`](#errors), [`invalid_body`](#errors), [`auth_passkeys_unavailable`](#errors), [`auth_ceremony_invalid`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`auth_code_invalid`](#errors), [`auth_cross_origin`](#errors), [`auth_unknown_credential`](#errors), [`auth_assertion_failed`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`auth_last_method`](#errors), [`account_mismatch`](#errors), [`wire_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors), [`auth_second_factor_unavailable`](#errors) |

### `GET /api/auth/webauthn/signals` auth.webauthn.signals

Answers the passkeys and user details the browser's WebAuthn signal calls report

Answers the passkeys and user details the browser's WebAuthn signal calls report.

Access\: a signed-in session, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`)

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

Answers of auth.webauthn.signals

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`PasskeySignals`](#shape-passkeysignals) |

Reasons of auth.webauthn.signals

| Code | Reasons |
| --- | --- |
| `auth_session_expired` | `old_cookie`, `session_gone` |

Errors of auth.webauthn.signals

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`auth_passkeys_unavailable`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `GET /.well-known/change-password` auth.well\_known.change\_password

Redirects a password manager to the app's change-password page

Redirects a password manager to the app's change-password page.

Access\: public\: no credential

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

Answers of auth.well\_known.change\_password

| Status | Answer |
| --- | --- |
| 302 Found | no body; header `Location` |

Errors of auth.well\_known.change\_password

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |

### `GET /.well-known/passkey-endpoints` auth.well\_known.passkey\_endpoints

Answers a credential manager the app's passkey pages and the algorithms a registration offers while passkeys work

Answers a credential manager the app's passkey pages and the algorithms a registration offers while passkeys work.

Access\: public\: no credential

Adapter\: `access`

Admitted by\: `access`, which decides itself who may call this

Answers of auth.well\_known.passkey\_endpoints

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`PasskeyEndpointsResponse`](#shape-passkeyendpointsresponse) |

Errors of auth.well\_known.passkey\_endpoints

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

## Area `backups`

The backups of the app\: each night's, those by hand and by a key, and the way back to one. No call hands out a file.

### `GET /api/backups/attempts/{attempt}` backups.attempts.get

Read how an attempt went

Answers whether the backup is made, or its settings are back. The app knows the last twenty attempts until it ends. After that the list of the backups says what was made, and the history of the settings what was changed.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `backupapi`

Parameters of backups.attempts.get

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `attempt` | path | yes | string | `1` to `255` bytes | |

Answers of backups.attempts.get

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Attempt`](#shape-attempt) |

Errors of backups.attempts.get

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`invalid_path`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_running`](#errors), [`backup_folder_gone`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/backups/back` backups.back

Go back to an earlier state

Replaces all data of the app with that of an earlier state, as bringing a backup back does.

Access\: a signed-in session with scope `owner`, after a recent full sign-in, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `owner`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `backupapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Back`](#shape-back)

Parameters of backups.back

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of backups.back

| Status | Answer |
| --- | --- |
| 202 Accepted | JSON [`Asked`](#shape-asked) |

Errors of backups.back

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_body`](#errors), [`invalid_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_running`](#errors), [`backup_not_agreed`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`backup_folder_gone`](#errors), [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/backups/folders` backups.folders

Read the folders to choose from

Answers the folders that can hold the backups, by name, whether each lies on the disk of the data, and which one is chosen.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `backupapi`

Answers of backups.folders

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Folders`](#shape-folders) |

Errors of backups.folders

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_running`](#errors), [`backup_folder_gone`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/backups/make` backups.make

Make a backup now

Begins a backup and answers the name of the attempt. Read that attempt until it has ended. An API key makes one in five minutes.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `backupapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of backups.make

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of backups.make

| Status | Answer |
| --- | --- |
| 202 Accepted | JSON [`Attempt`](#shape-attempt) |

Errors of backups.make

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_running`](#errors), [`backup_folder_gone`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`backup_recent`](#errors), [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/backups/move` backups.move

Choose the folder for the backups

Sends the backups to another folder from now on. Those that are there already stay where they are.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `backupapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Move`](#shape-move)

Parameters of backups.move

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of backups.move

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Errors of backups.move

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_body`](#errors), [`invalid_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_running`](#errors), [`backup_folder_gone`](#errors), [`backup_folder_closed`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/backups/replaced` backups.replaced

Read the earlier states of the app

Answers what an update, a restore or a reset has replaced, until when it is kept, and whether this version can go back to it.

Access\: an API key with scope `view`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `view` or `key` (HTTP bearer) with scope `view`

Adapter\: `backupapi`

Answers of backups.replaced

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Replaced`](#shape-replaced) |

Errors of backups.replaced

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_running`](#errors), [`backup_folder_gone`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/backups/restore` backups.restore

Bring a backup back

Replaces all data of the app with that of the backup. The app starts again for it. What was there before stays among the earlier states. The state of the backups says how it went, under the time that this call answers.

Access\: a signed-in session with scope `owner`, after a recent full sign-in, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `owner`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `backupapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Restore`](#shape-restore)

Parameters of backups.restore

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of backups.restore

| Status | Answer |
| --- | --- |
| 202 Accepted | JSON [`Asked`](#shape-asked) |

Errors of backups.restore

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_folder_gone`](#errors), [`backup_running`](#errors), [`backup_not_agreed`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/backups/runs` backups.runs

Read which backups there are

Answers each backup with when, why and by whom it was made, how much is in it, what is not, and whether this version can take it back. The newest is first.

Access\: an API key with scope `view`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `view` or `key` (HTTP bearer) with scope `view`

Adapter\: `backupapi`

Answers of backups.runs

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Runs`](#shape-runs) |

Errors of backups.runs

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_folder_gone`](#errors), [`backup_running`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `DELETE /api/backups/runs/{run}` backups.runs.delete

Delete a backup

Deletes a backup with all its files, for good.

Access\: a signed-in session with scope `owner`, after a recent full sign-in, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `owner`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `backupapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of backups.runs.delete

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `run` | path | yes | string | `1` to `255` bytes | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of backups.runs.delete

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Errors of backups.runs.delete

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`invalid_path`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_running`](#errors), [`backup_folder_gone`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/backups/settings` backups.settings

Bring back the settings of a backup alone

Begins to bring back the settings of a backup and answers the name of the attempt. Read that attempt until it has ended. The data of today stays, and the app goes on running. What belongs to this installation, such as its address, stays, and the values of the backup are offered. A backup has no secrets, so the attempt names those that a person has to type. It asks for the rights that bringing in a file of settings asks for.

Access\: a signed-in session with scope `owner`, after a recent full sign-in, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `owner`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `backupapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`SettingsOf`](#shape-settingsof)

Parameters of backups.settings

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of backups.settings

| Status | Answer |
| --- | --- |
| 202 Accepted | JSON [`Attempt`](#shape-attempt) |

Errors of backups.settings

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`right_missing`](#errors), [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_running`](#errors), [`backup_folder_gone`](#errors), [`backup_not_agreed`](#errors), [`backup_newer`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`backup_older`](#errors), [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/backups/setup/folders` backups.setup.folders

Read the folders to choose from during the setup

Answers the folders that can hold the backups, by name, whether each lies on the disk of the data, and which one is chosen.

Access\: an API key

Credentials\: `setup` (header `X-Auth-Setup-Token`)

Adapter\: `backupapi`

Answers of backups.setup.folders

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Folders`](#shape-folders) |

Errors of backups.setup.folders

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_setup_refused`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`auth_https_required`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_running`](#errors), [`backup_folder_gone`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/backups/setup/move` backups.setup.move

Choose the folder for the backups during the setup

Sends the backups to another folder from now on. Those that are there already stay where they are.

Access\: an API key

Credentials\: `setup` (header `X-Auth-Setup-Token`)

Adapter\: `backupapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Move`](#shape-move)

Parameters of backups.setup.move

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of backups.setup.move

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Errors of backups.setup.move

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_body`](#errors), [`invalid_body`](#errors), [`idempotency_key_unsupported`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_setup_refused`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`auth_https_required`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_running`](#errors), [`backup_folder_gone`](#errors), [`backup_folder_closed`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/backups/setup/restore` backups.setup.restore

Bring a backup back during the setup

Replaces all data of the app with that of the backup. The app starts again for it. What was there before stays among the earlier states. The state of the backups says how it went, under the time that this call answers.

Access\: an API key

Credentials\: `setup` (header `X-Auth-Setup-Token`)

Adapter\: `backupapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Restore`](#shape-restore)

Parameters of backups.setup.restore

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of backups.setup.restore

| Status | Answer |
| --- | --- |
| 202 Accepted | JSON [`Asked`](#shape-asked) |

Errors of backups.setup.restore

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`idempotency_key_unsupported`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_setup_refused`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`auth_https_required`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_folder_gone`](#errors), [`backup_running`](#errors), [`backup_not_agreed`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/backups/setup/runs` backups.setup.runs

Read which backups there are during the setup

Answers each backup with when, why and by whom it was made, how much is in it, what is not, and whether this version can take it back. The newest is first.

Access\: an API key

Credentials\: `setup` (header `X-Auth-Setup-Token`)

Adapter\: `backupapi`

Answers of backups.setup.runs

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Runs`](#shape-runs) |

Errors of backups.setup.runs

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_setup_refused`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`auth_https_required`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_folder_gone`](#errors), [`backup_running`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/backups/setup/state` backups.setup.state

Read how the backups stand during the setup

Answers when the last good one was made, whether one is being made, what is wrong, how many of each thing there are now, in which time zone the hour of the nightly one is, and how the last way back went.

Access\: an API key

Credentials\: `setup` (header `X-Auth-Setup-Token`)

Adapter\: `backupapi`

Answers of backups.setup.state

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`State`](#shape-state) |

Errors of backups.setup.state

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`auth_setup_refused`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`auth_https_required`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_running`](#errors), [`backup_folder_gone`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/backups/state` backups.state

Read how the backups stand

Answers when the last good one was made, whether one is being made, what is wrong, how many of each thing there are now, in which time zone the hour of the nightly one is, and how the last way back went.

Access\: an API key with scope `view`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `view` or `key` (HTTP bearer) with scope `view`

Adapter\: `backupapi`

Answers of backups.state

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`State`](#shape-state) |

Errors of backups.state

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_running`](#errors), [`backup_folder_gone`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/backups/withdraw` backups.withdraw

Take back what waits for the restart

Takes back a wish for a backup or an earlier state that waits because the app has not started again. It names the one it means, and is refused when that one does not wait any more.

Access\: a signed-in session with scope `owner`, after a recent full sign-in, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `owner`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `backupapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Withdraw`](#shape-withdraw)

Parameters of backups.withdraw

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of backups.withdraw

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Errors of backups.withdraw

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_body`](#errors), [`invalid_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`backup_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`backup_running`](#errors), [`backup_folder_gone`](#errors), [`backup_newer`](#errors), [`backup_older`](#errors), [`backup_damaged`](#errors), [`backup_other_app`](#errors), [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

## Area `document`

The API's own description\: its version, its OpenAPI document, its reference page and its API catalog.

### `GET /.well-known/api-catalog` document.api\_catalog

Read the API catalog

Answers the RFC 9727 API catalog, which links this API's document and reference.

Access\: public\: no credential

Adapter\: `document`

Answers of document.api\_catalog

| Status | Answer |
| --- | --- |
| 200 OK | bytes of `application/linkset+json` |

Errors of document.api\_catalog

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`auth_https_required`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 426 Upgrade Required | [`http11_required`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |

### `GET /api/openapi.json` document.get

Read the API document

Answers this API's committed OpenAPI document.

Access\: public\: no credential

Adapter\: `document`

Answers of document.get

| Status | Answer |
| --- | --- |
| 200 OK | JSON any JSON value |

Errors of document.get

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`auth_https_required`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 426 Upgrade Required | [`http11_required`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |

### `GET /api/reference` document.reference

Read the API reference

Answers the reference page rendered from this API's OpenAPI document.

Access\: public\: no credential

Adapter\: `document`

Answers of document.reference

| Status | Answer |
| --- | --- |
| 200 OK | bytes of `text/html` |

Errors of document.reference

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`auth_https_required`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 426 Upgrade Required | [`http11_required`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |

### `GET /api/version` document.version

Read the API version

Answers the API's version, which every other answer carries as `Wire-Version`. A program asks here before its first write, and stops when it does not fit\: it fits when the first numbers are the same and the server's second number is not lower.

Access\: public\: no credential

Adapter\: `document`

Answers of document.version

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`VersionAnswer`](#shape-versionanswer) |

Errors of document.version

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 403 Forbidden | [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`auth_https_required`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |

## Area `lists`

Tells a page when a list it shows has changed, so that it reads the list again.

### `GET /api/lists/live` lists.live

Hear when a list changes

Says at which version each of the lists is\: when the stream opens, after each change, and at least every 15 seconds. A list shown at another version than the one said is read again. A list that is missing may not be read by the caller.

Access\: an API key with scope `view`, not counted as session activity

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `view` or `key` (HTTP bearer) with scope `view`

Parameters of lists.live

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `kind` | query | yes | array of string | `1` to `64` items; one name=value per element | |

Answers of lists.live

| Status | Answer |
| --- | --- |
| 200 OK | an event stream (`text/event-stream`) of the events below |

Events of lists.live

| Event | Data |
| --- | --- |
| `lists` | [`ListsWord`](#shape-listsword) |

Errors of lists.live

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_query`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors), [`held_limit`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `GET /api/lists/now` lists.now

Ask at which version lists are

Answers once what lists.live says, for a client that cannot hold a stream open.

Access\: an API key with scope `view`, not counted as session activity

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `view` or `key` (HTTP bearer) with scope `view`

Parameters of lists.now

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `kind` | query | yes | array of string | `1` to `64` items; one name=value per element | |

Answers of lists.now

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`ListsWord`](#shape-listsword) |

Errors of lists.now

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_query`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

## Area `needs`

What waits for a person\: what is wrong, and what somebody has to decide.

### `GET /api/needs` needs.list

List what waits for you

Answers what is wrong first, then what somebody has to decide, then what has stood still for long, and in each the oldest first.

Access\: an API key with scope `view`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `view` or `key` (HTTP bearer) with scope `view`

Adapter\: `needsapi`

Parameters of needs.list

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `code` | query | no | array of string | `1` to `32` items; unique items; one name=value per element | |
| `level` | query | no | array of [`NeedLevel`](#shape-needlevel) | `1` to `3` items; unique items; one name=value per element | |
| `new` | query | no | boolean | | |
| `muted` | query | no | boolean | | |
| `counts` | query | no | boolean | | |
| `cursor` | query | no | string | at most `1416` bytes | |
| `limit` | query | no | integer | `1` to `200` | |

Answers of needs.list

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`NeedList`](#shape-needlist) |

Errors of needs.list

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_query`](#errors), [`cursor_invalid`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`sealing_key_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/needs/mute` needs.mute

Mute what waits

Takes entries out of the list, for everybody, until something new happens there or until a time. Send each with the mark that the list had. Each entry is judged by itself\: refused names those that were not muted, because they are gone or something new has happened there, and the others are muted. A mute changes no metric and no alert.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `needsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`muteRequest`](#shape-muterequest)

Parameters of needs.mute

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of needs.mute

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Muted`](#shape-muted) |

Errors of needs.mute

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/needs/seen` needs.seen

Say that you have seen the list

Keeps when you have last seen what waits\: only what comes up later is new for you then. The time never goes back, and one that has not come yet counts as now. A key cannot do this, so that an agent does not take the new away from a person.

Access\: a signed-in session with scope `view`, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `view`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `needsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`seenRequest`](#shape-seenrequest)

Parameters of needs.seen

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of needs.seen

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Errors of needs.seen

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_body`](#errors), [`invalid_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/needs/unmute` needs.unmute

End a mute

Puts entries back into the list, for everybody. One that nobody has muted stays as it is.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `needsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`unmuteRequest`](#shape-unmuterequest)

Parameters of needs.unmute

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of needs.unmute

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Errors of needs.unmute

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_body`](#errors), [`invalid_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

## Area `settings`

The settings of the app\: each section by itself, their history, and all of them as one file.

### `GET /api/settings/backups` settings.backups.get

Read the settings Backups

Answers the section as it is, with the tag for its next save. Of each secret it says how it is, never what it is.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Answers of settings.backups.get

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Settings`](#shape-view_settings) |

Errors of settings.backups.get

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `PUT /api/settings/backups` settings.backups.save

Save the settings Backups

Saves the section whole and answers it as it is then. A secret that is left out or empty stays, and clear removes one.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it. Actions\: `keep_fewer_backups`.

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) a client sends it again by itself, with the same tag

Check\: [`settings.backups.save.check`](#post-apisettingsbackupscheck-settingsbackupssavecheck) takes the same request, changes nothing and says what this call would refuse; it warns with `save_deletes`

Request body\: JSON [`Save_Settings_NoSecrets`](#shape-save_settings_nosecrets)

Parameters of settings.backups.save

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `If-Match` | header | yes | string | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of settings.backups.save

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Settings`](#shape-view_settings) |

Reasons of settings.backups.save

| Code | Reasons |
| --- | --- |
| `right_missing` | , and reasons not listed here |

Errors of settings.backups.save

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`if_match_invalid`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`right_missing`](#errors), [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_recent_auth_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`settings_file_foreign`](#errors) |
| 428 Precondition Required | [`if_match_required`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/settings/backups/check` settings.backups.save.check

Check settings.backups.save

Takes what settings.backups.save takes and saves nothing. It answers which fields that call would refuse, which values cannot be chosen now, and what it warns of.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Save_Settings_NoSecrets`](#shape-save_settings_nosecrets)

Parameters of settings.backups.save.check

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of settings.backups.save.check

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Checked`](#shape-checked) |

Reasons of settings.backups.save.check

| Code | Reasons |
| --- | --- |
| `right_missing` | , and reasons not listed here |

Errors of settings.backups.save.check

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`right_missing`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/settings/changes` settings.changes

Page through the history of the settings

Answers who changed which fields and when, newest first. It never has a value. It holds the last 1,000 changes, and only those of sections that the caller may read.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Parameters of settings.changes

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `cursor` | query | no | string | at most `1416` bytes | |
| `limit` | query | no | integer | `1` to `200` | |

Answers of settings.changes

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`List_Change`](#shape-list_change) |

Errors of settings.changes

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_query`](#errors), [`cursor_invalid`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`sealing_key_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/settings/confirm` settings.confirm

Say that the settings are right

The app may go by its settings from now on. Where its data is older than its settings, and after a restore, the way back to an earlier state, a file or a new version has changed what it goes by, it deletes, trusts, shares and starts nothing by them until somebody has looked at them. Whoever says it needs what a save of every section needs, since a start value can delete as well. If-Match has the tag of the list of the sections. Read that list first and the values after it, and show them, also after stale\_version\: then nobody says yes to a value they have not seen. Once more changes nothing.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it. Actions\: `keep_fewer_backups`.

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of settings.confirm

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `If-Match` | header | yes | string | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of settings.confirm

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Reasons of settings.confirm

| Code | Reasons |
| --- | --- |
| `right_missing` | , and reasons not listed here |

Errors of settings.confirm

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`if_match_invalid`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`right_missing`](#errors), [`person_required`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`auth_recent_auth_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 428 Precondition Required | [`if_match_required`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/settings/export` settings.export

Take the settings away as a file

Answers one JSON file with every section, and the tables of the app that belong to its settings. No secret is in it, only which ones there were. It asks for the right of each section, and leaves out one that belongs to this installation when the caller may not read it.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Answers of settings.export

| Status | Answer |
| --- | --- |
| 200 OK | JSON any JSON value |

Reasons of settings.export

| Code | Reasons |
| --- | --- |
| `right_missing` | , and reasons not listed here |

Errors of settings.export

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`right_missing`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 426 Upgrade Required | [`http11_required`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/settings/general` settings.general.get

Read the settings General

Answers the section as it is, with the tag for its next save. Of each secret it says how it is, never what it is.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Answers of settings.general.get

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_GeneralSettings`](#shape-view_generalsettings) |

Errors of settings.general.get

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `PUT /api/settings/general` settings.general.save

Save the settings General

Saves the section whole and answers it as it is then. A secret that is left out or empty stays, and clear removes one.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) a client sends it again by itself, with the same tag

Check\: [`settings.general.save.check`](#post-apisettingsgeneralcheck-settingsgeneralsavecheck) takes the same request, changes nothing and says what this call would refuse

Request body\: JSON [`Save_GeneralSettings_NoSecrets`](#shape-save_generalsettings_nosecrets)

Parameters of settings.general.save

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `If-Match` | header | yes | string | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of settings.general.save

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_GeneralSettings`](#shape-view_generalsettings) |

Errors of settings.general.save

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`if_match_invalid`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`settings_file_foreign`](#errors) |
| 428 Precondition Required | [`if_match_required`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/settings/general/check` settings.general.save.check

Check settings.general.save

Takes what settings.general.save takes and saves nothing. It answers which fields that call would refuse, which values cannot be chosen now, and what it warns of.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Save_GeneralSettings_NoSecrets`](#shape-save_generalsettings_nosecrets)

Parameters of settings.general.save.check

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of settings.general.save.check

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Checked`](#shape-checked) |

Errors of settings.general.save.check

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/settings/import` settings.import

Bring a file of settings in

Takes a file that this app has written, all of it or nothing, in place of what is there. What belongs to this installation, such as its address, stays, and the values of the file are offered where the caller may save all of them. A field that is refused is named by its section, such as mail.port. It asks for the right of every other section, and for what a deletion asks for when a value of it deletes something. What the app deletes, trusts, shares or starts by a value that the file has changed waits until somebody confirms the settings. With the tag of settings.import.check it is refused for another file, and when anything has been saved since that check.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON any JSON value

Parameters of settings.import

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `tag` | query | no | string | `1` to `64` bytes | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of settings.import

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Imported`](#shape-imported) |

Reasons of settings.import

| Code | Reasons |
| --- | --- |
| `right_missing` | , and reasons not listed here |

Errors of settings.import

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`bad_query`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`right_missing`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors), [`upload_over_cap`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`settings_file_newer`](#errors), [`settings_file_too_old`](#errors), [`settings_file_breaks_rule`](#errors), [`secret_in_the_open`](#errors), [`command_not_found`](#errors), [`folder_not_there`](#errors), [`folder_not_enterable`](#errors), [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/settings/import/check` settings.import.check

Say what a file of settings would change

Takes the file that settings.import takes, and saves nothing. It answers what would change, with the values that each section would have, what would be refused, what the new values delete, and which secrets somebody has to type. Where a value deletes something, the import asks for the right, the person or the recent sign-in that the deletion takes, and this call does not say whether the caller has them. It asks for the right to read each section beside the right to save it.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON any JSON value

Parameters of settings.import.check

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of settings.import.check

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`CheckedFile`](#shape-checkedfile) |

Reasons of settings.import.check

| Code | Reasons |
| --- | --- |
| `right_missing` | , and reasons not listed here |

Errors of settings.import.check

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`right_missing`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors), [`upload_over_cap`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`settings_file_newer`](#errors), [`settings_file_too_old`](#errors), [`settings_file_breaks_rule`](#errors), [`secret_in_the_open`](#errors), [`command_not_found`](#errors), [`folder_not_there`](#errors), [`folder_not_enterable`](#errors), [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/settings/log` settings.log.get

Read the settings Log

Answers the section as it is, with the tag for its next save. Of each secret it says how it is, never what it is.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Answers of settings.log.get

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Log`](#shape-view_log) |

Errors of settings.log.get

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `PUT /api/settings/log` settings.log.save

Save the settings Log

Saves the section whole and answers it as it is then. A secret that is left out or empty stays, and clear removes one.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) a client sends it again by itself, with the same tag

Check\: [`settings.log.save.check`](#post-apisettingslogcheck-settingslogsavecheck) takes the same request, changes nothing and says what this call would refuse

Request body\: JSON [`Save_Log_NoSecrets`](#shape-save_log_nosecrets)

Parameters of settings.log.save

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `If-Match` | header | yes | string | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of settings.log.save

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Log`](#shape-view_log) |

Errors of settings.log.save

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`if_match_invalid`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`settings_file_foreign`](#errors) |
| 428 Precondition Required | [`if_match_required`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/settings/log/check` settings.log.save.check

Check settings.log.save

Takes what settings.log.save takes and saves nothing. It answers which fields that call would refuse, which values cannot be chosen now, and what it warns of.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Save_Log_NoSecrets`](#shape-save_log_nosecrets)

Parameters of settings.log.save.check

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of settings.log.save.check

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Checked`](#shape-checked) |

Errors of settings.log.save.check

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/settings/sections` settings.sections

List the sections of the settings

Answers each section that the caller may read, without its values\: whether anybody has saved it, whether something of it is no longer valid, and whether a secret has to be typed again. It says as well what the app cannot work without and is not set now, and whether somebody has confirmed the settings\: until then the app deletes, trusts and shares nothing by them.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Answers of settings.sections

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Sections`](#shape-sections) |

Errors of settings.sections

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/settings/shell` settings.shell.get

Read the settings Shell

Answers the section as it is, with the tag for its next save. Of each secret it says how it is, never what it is.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Answers of settings.shell.get

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Shell`](#shape-view_shell) |

Errors of settings.shell.get

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `PUT /api/settings/shell` settings.shell.save

Save the settings Shell

Saves the section whole and answers it as it is then. A secret that is left out or empty stays, and clear removes one.

Access\: an API key with scope `commands`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `commands` or `key` (HTTP bearer) with scope `commands`

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) a client sends it again by itself, with the same tag

Check\: [`settings.shell.save.check`](#post-apisettingsshellcheck-settingsshellsavecheck) takes the same request, changes nothing and says what this call would refuse

Request body\: JSON [`Save_Shell_NoSecrets`](#shape-save_shell_nosecrets)

Parameters of settings.shell.save

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `If-Match` | header | yes | string | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of settings.shell.save

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Shell`](#shape-view_shell) |

Reasons of settings.shell.save

| Code | Reasons |
| --- | --- |
| `right_missing` | , and reasons not listed here |

Errors of settings.shell.save

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`if_match_invalid`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`right_missing`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`command_not_found`](#errors), [`folder_not_there`](#errors), [`folder_not_enterable`](#errors), [`settings_file_foreign`](#errors) |
| 428 Precondition Required | [`if_match_required`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/settings/shell/check` settings.shell.save.check

Check settings.shell.save

Takes what settings.shell.save takes and saves nothing. It answers which fields that call would refuse, which values cannot be chosen now, and what it warns of.

Access\: an API key with scope `commands`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `commands` or `key` (HTTP bearer) with scope `commands`

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Save_Shell_NoSecrets`](#shape-save_shell_nosecrets)

Parameters of settings.shell.save.check

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of settings.shell.save.check

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Checked`](#shape-checked) |

Reasons of settings.shell.save.check

| Code | Reasons |
| --- | --- |
| `right_missing` | , and reasons not listed here |

Errors of settings.shell.save.check

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`right_missing`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`command_not_found`](#errors), [`folder_not_there`](#errors), [`folder_not_enterable`](#errors), [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/settings/tabs` settings.tabs.get

Read the settings Tabs

Answers the section as it is, with the tag for its next save. Of each secret it says how it is, never what it is.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Answers of settings.tabs.get

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Tabs`](#shape-view_tabs) |

Errors of settings.tabs.get

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `PUT /api/settings/tabs` settings.tabs.save

Save the settings Tabs

Saves the section whole and answers it as it is then. A secret that is left out or empty stays, and clear removes one.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) a client sends it again by itself, with the same tag

Check\: [`settings.tabs.save.check`](#post-apisettingstabscheck-settingstabssavecheck) takes the same request, changes nothing and says what this call would refuse

Request body\: JSON [`Save_Tabs_NoSecrets`](#shape-save_tabs_nosecrets)

Parameters of settings.tabs.save

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `If-Match` | header | yes | string | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of settings.tabs.save

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Tabs`](#shape-view_tabs) |

Errors of settings.tabs.save

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`if_match_invalid`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`settings_file_foreign`](#errors) |
| 428 Precondition Required | [`if_match_required`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/settings/tabs/check` settings.tabs.save.check

Check settings.tabs.save

Takes what settings.tabs.save takes and saves nothing. It answers which fields that call would refuse, which values cannot be chosen now, and what it warns of.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Save_Tabs_NoSecrets`](#shape-save_tabs_nosecrets)

Parameters of settings.tabs.save.check

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of settings.tabs.save.check

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Checked`](#shape-checked) |

Errors of settings.tabs.save.check

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/settings/terminals` settings.terminals.get

Read the settings Terminals

Answers the section as it is, with the tag for its next save. Of each secret it says how it is, never what it is.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Answers of settings.terminals.get

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Terminals`](#shape-view_terminals) |

Errors of settings.terminals.get

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `PUT /api/settings/terminals` settings.terminals.save

Save the settings Terminals

Saves the section whole and answers it as it is then. A secret that is left out or empty stays, and clear removes one.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) a client sends it again by itself, with the same tag

Check\: [`settings.terminals.save.check`](#post-apisettingsterminalscheck-settingsterminalssavecheck) takes the same request, changes nothing and says what this call would refuse

Request body\: JSON [`Save_Terminals_NoSecrets`](#shape-save_terminals_nosecrets)

Parameters of settings.terminals.save

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `If-Match` | header | yes | string | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of settings.terminals.save

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Terminals`](#shape-view_terminals) |

Errors of settings.terminals.save

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`if_match_invalid`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`settings_file_foreign`](#errors) |
| 428 Precondition Required | [`if_match_required`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/settings/terminals/check` settings.terminals.save.check

Check settings.terminals.save

Takes what settings.terminals.save takes and saves nothing. It answers which fields that call would refuse, which values cannot be chosen now, and what it warns of.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Save_Terminals_NoSecrets`](#shape-save_terminals_nosecrets)

Parameters of settings.terminals.save.check

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of settings.terminals.save.check

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Checked`](#shape-checked) |

Errors of settings.terminals.save.check

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

## Area `signin`

The settings of the app\: each section by itself, their history, and all of them as one file.

### `GET /api/signin/address` signin.address.get

Read the settings Address

Answers the section as it is, with the tag for its next save. Of each secret it says how it is, never what it is.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Answers of signin.address.get

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Address`](#shape-view_address) |

Errors of signin.address.get

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `PUT /api/signin/address` signin.address.save

Save the settings Address

Saves the section whole and answers it as it is then. A secret that is left out or empty stays, and clear removes one.

Access\: a signed-in session with scope `owner`, after a recent full sign-in, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `owner`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) a client sends it again by itself, with the same tag

Check\: [`signin.address.save.check`](#post-apisigninaddresscheck-signinaddresssavecheck) takes the same request, changes nothing and says what this call would refuse; it warns with `address_passkeys_stop`, `address_people_locked_out`, `provider_new_return_address`

Request body\: JSON [`Save_Address_NoSecrets`](#shape-save_address_nosecrets)

Parameters of signin.address.save

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `If-Match` | header | yes | string | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of signin.address.save

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Address`](#shape-view_address) |

Errors of signin.address.save

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`if_match_invalid`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`auth_right_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`address_opened_elsewhere`](#errors), [`address_hidden_by_proxy`](#errors), [`address_needs_number`](#errors), [`address_old_name_missing`](#errors), [`address_shuts_this_page`](#errors), [`provider_needs_address`](#errors), [`settings_file_foreign`](#errors) |
| 428 Precondition Required | [`if_match_required`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/signin/address/check` signin.address.save.check

Check signin.address.save

Takes what signin.address.save takes and saves nothing. It answers which fields that call would refuse, which values cannot be chosen now, and what it warns of.

Access\: a signed-in session with scope `owner`, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `owner`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Save_Address_NoSecrets`](#shape-save_address_nosecrets)

Parameters of signin.address.save.check

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of signin.address.save.check

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Checked`](#shape-checked) |

Errors of signin.address.save.check

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`auth_right_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`address_opened_elsewhere`](#errors), [`address_hidden_by_proxy`](#errors), [`address_needs_number`](#errors), [`address_old_name_missing`](#errors), [`address_shuts_this_page`](#errors), [`provider_needs_address`](#errors), [`settings_file_foreign`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/signin/changes` signin.changes

Page through the history of the settings

Answers who changed which fields and when, newest first. It never has a value. It holds the last 1,000 changes, and only those of sections that the caller may read.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Parameters of signin.changes

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `cursor` | query | no | string | at most `1416` bytes | |
| `limit` | query | no | integer | `1` to `200` | |

Answers of signin.changes

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`List_Change`](#shape-list_change) |

Errors of signin.changes

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_query`](#errors), [`cursor_invalid`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`sealing_key_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/signin/export` signin.export

Take the settings away as a file

Answers one JSON file with every section, and the tables of the app that belong to its settings. No secret is in it, only which ones there were. It asks for the right of each section, and leaves out one that belongs to this installation when the caller may not read it.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Answers of signin.export

| Status | Answer |
| --- | --- |
| 200 OK | JSON any JSON value |

Reasons of signin.export

| Code | Reasons |
| --- | --- |
| `right_missing` | , and reasons not listed here |

Errors of signin.export

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`right_missing`](#errors), [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 426 Upgrade Required | [`http11_required`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/signin/factors` signin.factors.get

Read the settings How people sign in

Answers the section as it is, with the tag for its next save. Of each secret it says how it is, never what it is.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Answers of signin.factors.get

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Factors`](#shape-view_factors) |

Errors of signin.factors.get

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `PUT /api/signin/factors` signin.factors.save

Save the settings How people sign in

Saves the section whole and answers it as it is then. A secret that is left out or empty stays, and clear removes one.

Access\: a signed-in session with scope `owner`, after a recent full sign-in, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `owner`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) a client sends it again by itself, with the same tag

Check\: [`signin.factors.save.check`](#post-apisigninfactorscheck-signinfactorssavecheck) takes the same request, changes nothing and says what this call would refuse; it warns with `factors_people_locked_out`, `factors_sign_in_again`

Request body\: JSON [`Save_Factors_NoSecrets`](#shape-save_factors_nosecrets)

Parameters of signin.factors.save

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `If-Match` | header | yes | string | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of signin.factors.save

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Factors`](#shape-view_factors) |

Errors of signin.factors.save

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`if_match_invalid`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`auth_right_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`factors_owner_needs_one`](#errors), [`factors_yours_first`](#errors), [`settings_file_foreign`](#errors) |
| 428 Precondition Required | [`if_match_required`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/signin/factors/check` signin.factors.save.check

Check signin.factors.save

Takes what signin.factors.save takes and saves nothing. It answers which fields that call would refuse, which values cannot be chosen now, and what it warns of.

Access\: a signed-in session with scope `owner`, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `owner`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Save_Factors_NoSecrets`](#shape-save_factors_nosecrets)

Parameters of signin.factors.save.check

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of signin.factors.save.check

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Checked`](#shape-checked) |

Errors of signin.factors.save.check

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`auth_right_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`factors_owner_needs_one`](#errors), [`factors_yours_first`](#errors), [`settings_file_foreign`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/signin/import` signin.import

Bring a file of settings in

Takes a file that this app has written, all of it or nothing, in place of what is there. What belongs to this installation, such as its address, stays, and the values of the file are offered where the caller may save all of them. A field that is refused is named by its section, such as mail.port. It asks for the right of every other section, and for what a deletion asks for when a value of it deletes something. What the app deletes, trusts, shares or starts by a value that the file has changed waits until somebody confirms the settings. With the tag of signin.import.check it is refused for another file, and when anything has been saved since that check.

Access\: a signed-in session with scope `owner`, after a recent full sign-in, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `owner`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON any JSON value

Parameters of signin.import

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `tag` | query | no | string | `1` to `64` bytes | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of signin.import

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Imported`](#shape-imported) |

Reasons of signin.import

| Code | Reasons |
| --- | --- |
| `right_missing` | , and reasons not listed here |

Errors of signin.import

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`bad_query`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`right_missing`](#errors), [`auth_recent_auth_required`](#errors), [`auth_right_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors), [`upload_over_cap`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`settings_file_newer`](#errors), [`settings_file_too_old`](#errors), [`settings_file_breaks_rule`](#errors), [`secret_in_the_open`](#errors), [`address_opened_elsewhere`](#errors), [`address_hidden_by_proxy`](#errors), [`address_needs_number`](#errors), [`address_old_name_missing`](#errors), [`address_shuts_this_page`](#errors), [`provider_needs_address`](#errors), [`factors_owner_needs_one`](#errors), [`factors_yours_first`](#errors), [`certificate_bad_path`](#errors), [`certificate_expired`](#errors), [`certificate_half`](#errors), [`certificate_link_broken`](#errors), [`certificate_malformed`](#errors), [`certificate_mismatch`](#errors), [`certificate_missing`](#errors), [`certificate_no_host_name`](#errors), [`certificate_not_yet_valid`](#errors), [`certificate_unreadable`](#errors), [`reach_shuts_this_page`](#errors), [`reach_certificate_needs_number`](#errors), [`reach_addresses_unread`](#errors), [`settings_file_foreign`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/signin/reach` signin.reach.get

Read the settings Proxies, certificate and monitoring

Answers the section as it is, with the tag for its next save. Of each secret it says how it is, never what it is.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Answers of signin.reach.get

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Reach`](#shape-view_reach) |

Errors of signin.reach.get

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `PUT /api/signin/reach` signin.reach.save

Save the settings Proxies, certificate and monitoring

Saves the section whole and answers it as it is then. A secret that is left out or empty stays, and clear removes one.

Access\: a signed-in session with scope `owner`, after a recent full sign-in, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `owner`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) a client sends it again by itself, with the same tag

Check\: [`signin.reach.save.check`](#post-apisigninreachcheck-signinreachsavecheck) takes the same request, changes nothing and says what this call would refuse; it warns with `reach_gateway_trusted`, `reach_network_trusted`

Request body\: JSON [`Save_Reach_NoSecrets`](#shape-save_reach_nosecrets)

Parameters of signin.reach.save

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `If-Match` | header | yes | string | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of signin.reach.save

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Reach`](#shape-view_reach) |

Errors of signin.reach.save

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`if_match_invalid`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`auth_right_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`certificate_bad_path`](#errors), [`certificate_expired`](#errors), [`certificate_half`](#errors), [`certificate_link_broken`](#errors), [`certificate_malformed`](#errors), [`certificate_mismatch`](#errors), [`certificate_missing`](#errors), [`certificate_no_host_name`](#errors), [`certificate_not_yet_valid`](#errors), [`certificate_unreadable`](#errors), [`reach_shuts_this_page`](#errors), [`reach_certificate_needs_number`](#errors), [`reach_addresses_unread`](#errors), [`settings_file_foreign`](#errors) |
| 428 Precondition Required | [`if_match_required`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/signin/reach/check` signin.reach.save.check

Check signin.reach.save

Takes what signin.reach.save takes and saves nothing. It answers which fields that call would refuse, which values cannot be chosen now, and what it warns of.

Access\: a signed-in session with scope `owner`, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `owner`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Save_Reach_NoSecrets`](#shape-save_reach_nosecrets)

Parameters of signin.reach.save.check

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of signin.reach.save.check

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Checked`](#shape-checked) |

Errors of signin.reach.save.check

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`auth_right_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`certificate_bad_path`](#errors), [`certificate_expired`](#errors), [`certificate_half`](#errors), [`certificate_link_broken`](#errors), [`certificate_malformed`](#errors), [`certificate_mismatch`](#errors), [`certificate_missing`](#errors), [`certificate_no_host_name`](#errors), [`certificate_not_yet_valid`](#errors), [`certificate_unreadable`](#errors), [`reach_shuts_this_page`](#errors), [`reach_certificate_needs_number`](#errors), [`reach_addresses_unread`](#errors), [`settings_file_foreign`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/signin/sections` signin.sections

List the sections of the settings

Answers each section that the caller may read, without its values\: whether anybody has saved it, whether something of it is no longer valid, and whether a secret has to be typed again. It says as well what the app cannot work without and is not set now, and whether somebody has confirmed the settings\: until then the app deletes, trusts and shares nothing by them.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Answers of signin.sections

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Sections`](#shape-sections) |

Errors of signin.sections

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `GET /api/signin/stay` signin.stay.get

Read the settings How long somebody stays signed in

Answers the section as it is, with the tag for its next save. Of each secret it says how it is, never what it is.

Access\: an API key with scope `settings`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `settings` or `key` (HTTP bearer) with scope `settings`

Adapter\: `settingsapi`

Answers of signin.stay.get

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Stay`](#shape-view_stay) |

Errors of signin.stay.get

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 422 Unprocessable Entity | [`settings_file_foreign`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `PUT /api/signin/stay` signin.stay.save

Save the settings How long somebody stays signed in

Saves the section whole and answers it as it is then. A secret that is left out or empty stays, and clear removes one.

Access\: a signed-in session with scope `owner`, after a recent full sign-in, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `owner`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) a client sends it again by itself, with the same tag

Check\: [`signin.stay.save.check`](#post-apisigninstaycheck-signinstaysavecheck) takes the same request, changes nothing and says what this call would refuse

Request body\: JSON [`Save_Stay_NoSecrets`](#shape-save_stay_nosecrets)

Parameters of signin.stay.save

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `If-Match` | header | yes | string | | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of signin.stay.save

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`View_Stay`](#shape-view_stay) |

Errors of signin.stay.save

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`if_match_invalid`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`auth_right_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`settings_file_foreign`](#errors) |
| 428 Precondition Required | [`if_match_required`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

### `POST /api/signin/stay/check` signin.stay.save.check

Check signin.stay.save

Takes what signin.stay.save takes and saves nothing. It answers which fields that call would refuse, which values cannot be chosen now, and what it warns of.

Access\: a signed-in session with scope `owner`, a person's own session and never an API key

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `owner`

Person only\: Reachable only by a person's own session, stepped up where the row requires recent authentication, or by the owner's admin principal; by an API key only where the row takes keys and the app lets this one do it.

Adapter\: `settingsapi`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`Save_Stay_NoSecrets`](#shape-save_stay_nosecrets)

Parameters of signin.stay.save.check

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of signin.stay.save.check

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Checked`](#shape-checked) |

Errors of signin.stay.save.check

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`invalid_body`](#errors), [`bad_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_recent_auth_required`](#errors), [`auth_right_required`](#errors), [`person_required`](#errors), [`auth_https_required`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 412 Precondition Failed | [`stale_version`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 422 Unprocessable Entity | [`secret_in_the_open`](#errors), [`settings_file_foreign`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 502 Bad Gateway | [`outcome_unknown`](#errors) |
| 503 Service Unavailable | [`secret_without_key`](#errors), [`store_damaged`](#errors), [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |
| 507 Insufficient Storage | [`store_full`](#errors) |

## Area `status`

What is wrong with the app now, and which version runs.

### `GET /api/status/codes/all` status.codes.all

List what can be wrong

Answers every code that a condition in status.get can have\: how bad it is, what its id names, and what its facts mean.

Access\: an API key with scope `view`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `view` or `key` (HTTP bearer) with scope `view`

Answers of status.codes.all

| Status | Answer |
| --- | --- |
| 200 OK | JSON array of [`Code`](#shape-code) or null |

Errors of status.codes.all

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`accounts_unavailable`](#errors) |

### `GET /api/status` status.get

Read what is wrong now

Answers what is wrong with the app now, each as a code with its facts and since when, and the version that runs. When both lists are empty, all is well.

Access\: an API key with scope `view`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `view` or `key` (HTTP bearer) with scope `view`

Answers of status.get

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`Status`](#shape-status) |

Errors of status.get

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`store_unavailable`](#errors), [`accounts_unavailable`](#errors) |

## Area `terminals`

The terminals of this server\: programs that run on while no page is open.

### `GET /api/terminals/all` terminals.all

List all terminals

Answers every terminal in the order each page shows. While the server brings its saved terminals back, `restoring` is `true` and the list is empty.

Access\: an API key with scope `view`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `view` or `key` (HTTP bearer) with scope `view`

Adapter\: `terminals`

Answers of terminals.all

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`TerminalList`](#shape-terminallist) |

Errors of terminals.all

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`terminals_stopping`](#errors), [`accounts_unavailable`](#errors) |

### `POST /api/terminals/{id}/close` terminals.close

Close a terminal

Ends the program and everything it started. `terminal_unknown` means that the terminal is gone, so after a repeat it means done.

Access\: an API key with scope `tabs`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `tabs` or `key` (HTTP bearer) with scope `tabs`

Adapter\: `terminals`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Parameters of terminals.close

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | string | exactly `16` bytes | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of terminals.close

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Errors of terminals.close

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`terminal_unknown`](#errors), [`invalid_path`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`terminals_restoring`](#errors), [`terminal_close_unsaved`](#errors), [`terminals_stopping`](#errors), [`accounts_unavailable`](#errors) |

### `POST /api/terminals` terminals.create

Open a terminal

The caller makes the `id`, and the answer has the terminal's short name beside it. The same call again answers the same terminal, so it can be sent again after a lost answer. An `id` that was closed in the last 10 minutes answers `terminal_unknown`. With `if_none` it opens one only when none lives, and answers the first living one otherwise.

Access\: an API key with scope `tabs`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `tabs` or `key` (HTTP bearer) with scope `tabs`

Adapter\: `terminals`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`NewTerminal`](#shape-newterminal)

Parameters of terminals.create

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of terminals.create

| Status | Answer |
| --- | --- |
| 201 Created | JSON [`CreatedTerminal`](#shape-createdterminal) |

Reasons of terminals.create

| Code | Reasons |
| --- | --- |
| `terminal_not_ready` | `starting`, `installing`, `retrying`, `settings`, `failed` |

Errors of terminals.create

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_body`](#errors), [`invalid_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`terminal_unknown`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`terminal_limit`](#errors), [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`terminal_rate_limited`](#errors), [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`terminal_not_ready`](#errors), [`terminals_restoring`](#errors), [`terminals_stopping`](#errors), [`accounts_unavailable`](#errors) |

### `POST /api/terminals/{id}/hint` terminals.hint

Guess a title for a terminal

Shown while the terminal has no name and its program sets no title.

Access\: an API key with scope `tabs`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `tabs` or `key` (HTTP bearer) with scope `tabs`

Adapter\: `terminals`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`TerminalHint`](#shape-terminalhint)

Parameters of terminals.hint

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | string | exactly `16` bytes | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of terminals.hint

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Errors of terminals.hint

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_body`](#errors), [`invalid_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`terminal_unknown`](#errors), [`invalid_path`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`terminals_restoring`](#errors), [`terminals_stopping`](#errors), [`accounts_unavailable`](#errors) |

### `GET /api/terminals/messages` terminals.messages

List what programs said

Answers the messages and sounds of the last minute, at most the newest 100. Each has a number\: show those above the last one you know.

Access\: an API key with scope `screen`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `screen` or `key` (HTTP bearer) with scope `screen`

Adapter\: `terminals`

Answers of terminals.messages

| Status | Answer |
| --- | --- |
| 200 OK | JSON [`TerminalMessages`](#shape-terminalmessages) |

Errors of terminals.messages

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`terminals_stopping`](#errors), [`accounts_unavailable`](#errors) |

### `POST /api/terminals/{id}/move` terminals.move

Move a terminal

Puts it in front of the terminal `before`, or last without one. It moves one terminal, so two moves on two devices both count.

Access\: an API key with scope `tabs`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `tabs` or `key` (HTTP bearer) with scope `tabs`

Adapter\: `terminals`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`TerminalMove`](#shape-terminalmove)

Parameters of terminals.move

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | string | exactly `16` bytes | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of terminals.move

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Errors of terminals.move

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_body`](#errors), [`invalid_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`terminal_unknown`](#errors), [`invalid_path`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`terminal_order_stale`](#errors), [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`terminals_restoring`](#errors), [`terminals_stopping`](#errors), [`accounts_unavailable`](#errors) |

### `GET /api/terminals/{id}/open` terminals.open

Connect to a terminal

A WebSocket that carries the screen and what is typed. The engine's page describes [the messages](https://github.com/cplieger/web-terminal-engine/blob/dev/docs/wire-protocol.md).

Access\: an API key with scope `screen`, not counted as session activity

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `screen` or `key` (HTTP bearer) with scope `screen`

Adapter\: `terminals`

Check\: [`terminals.open.check`](#get-apiterminalsidopencheck-terminalsopencheck) takes the same request, changes nothing and says what this call would refuse

Parameters of terminals.open

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | string | exactly `16` bytes | |
| `account_expect` | query | no | string | pattern `"^[\\x20-\\x7E]*$"` | The account the page was built for\: the Account-Hint of the answer it was built from, without its quotes. A page can give a WebSocket no header, so it stands here. Required from a signed-in session. An API key omits it. Another account is refused account\_mismatch. |

Answers of terminals.open

| Status | Answer |
| --- | --- |
| 101 Switching Protocols | no body |

Errors of terminals.open

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`terminal_unknown`](#errors), [`invalid_path`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 426 Upgrade Required | [`websocket_required`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors), [`held_limit`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`terminals_restoring`](#errors), [`terminals_stopping`](#errors), [`accounts_unavailable`](#errors) |

### `GET /api/terminals/{id}/open/check` terminals.open.check

Check terminals.open

Opens nothing. It answers what terminals.open would refuse, which a browser tells no page, and 204 where that call would open.

Access\: an API key with scope `screen`, not counted as session activity

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `screen` or `key` (HTTP bearer) with scope `screen`

Adapter\: `terminals`

Parameters of terminals.open.check

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | string | exactly `16` bytes | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the page was built for, as an RFC 9651 String\: the Account-Hint of the answer it was built from. Required from a signed-in session, as the WebSocket this call is the check of requires it in its address. An API key omits it. Another account is refused account\_mismatch. |

Answers of terminals.open.check

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Errors of terminals.open.check

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`terminal_unknown`](#errors), [`invalid_path`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`account_mismatch`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors), [`held_limit`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`terminals_restoring`](#errors), [`terminals_stopping`](#errors), [`accounts_unavailable`](#errors) |

### `POST /api/terminals/{id}/rename` terminals.rename

Give a terminal a name

The name goes before the title of the program. An empty one gives the automatic title back.

Access\: an API key with scope `tabs`

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `tabs` or `key` (HTTP bearer) with scope `tabs`

Adapter\: `terminals`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`TerminalName`](#shape-terminalname)

Parameters of terminals.rename

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | string | exactly `16` bytes | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of terminals.rename

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Errors of terminals.rename

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_body`](#errors), [`invalid_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`terminal_unknown`](#errors), [`invalid_path`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`terminals_restoring`](#errors), [`terminals_stopping`](#errors), [`accounts_unavailable`](#errors) |

### `POST /api/terminals/{id}/seen` terminals.seen

Say that a terminal was seen

Marks its state as seen up to `status_seq`, for all devices. For a `program` that is no longer there it changes nothing.

Access\: an API key with scope `view`, not counted as session activity

Credentials\: `session` (cookie `__Host-senechal_session`) with scope `view` or `key` (HTTP bearer) with scope `view`

Adapter\: `terminals`

After a lost answer\: [`x-resend`](#sending-a-write-again) no client sends it again by itself

Request body\: JSON [`TerminalSeen`](#shape-terminalseen)

Parameters of terminals.seen

| Name | In | Required | Type | Constraints | Description |
| --- | --- | --- | --- | --- | --- |
| `id` | path | yes | string | exactly `16` bytes | |
| `Wire-Version` | header | no | string | `3` to `13` characters; pattern `"^[1-9][0-9]{0,5}\\.(?:0\|[1-9][0-9]{0,5})$"` | |
| `Account-Expect` | header | no | string | at least `2` characters; pattern `"^[\\x20-\\x7E]*$"` | The account the request was built for, as an RFC 9651 String\: the Account-Hint of the answer the screen was built from, "" signed out. Required on a write by a signed-in session; a write with no principal may omit it. A request authenticated by anything but a session must omit it. A malformed value, or one naming another account, is refused account\_mismatch. |

Answers of terminals.seen

| Status | Answer |
| --- | --- |
| 204 No Content | no body |

Errors of terminals.seen

| Status | Codes |
| --- | --- |
| 400 Bad Request | [`bad_body`](#errors), [`invalid_body`](#errors), [`idempotency_key_unsupported`](#errors), [`auth_mixed_credentials`](#errors), [`non_canonical_path`](#errors), [`forwarded_proto_required`](#errors) |
| 401 Unauthorized | [`auth_required`](#errors), [`auth_session_expired`](#errors), [`auth_key_invalid`](#errors) |
| 403 Forbidden | [`auth_right_required`](#errors), [`auth_https_required`](#errors), [`auth_forbidden`](#errors), [`host_not_allowed`](#errors), [`loopback_only`](#errors), [`cross_origin_refused`](#errors) |
| 404 Not Found | [`terminal_unknown`](#errors), [`invalid_path`](#errors), [`not_found`](#errors) |
| 405 Method Not Allowed | [`method_not_allowed`](#errors) |
| 409 Conflict | [`wire_mismatch`](#errors), [`account_mismatch`](#errors) |
| 413 Request Entity Too Large | [`body_too_large`](#errors) |
| 415 Unsupported Media Type | [`unsupported_media_type`](#errors) |
| 429 Too Many Requests | [`rate_limited`](#errors) |
| 500 Internal Server Error | [`internal_error`](#errors), [`internal_not_run`](#errors) |
| 503 Service Unavailable | [`terminals_restoring`](#errors), [`terminals_stopping`](#errors), [`accounts_unavailable`](#errors) |

## Errors

Every error code

| Code | Status | No effect | Before lookup | Adapter | Body | Remediation |
| --- | --- | --- | --- | --- | --- | --- |
| `account_mismatch` | 409 | yes | yes | | [the error envelope](#the-error-envelope) | Another account is signed in on this server now; reload, then act again as that account or sign in again. |
| `accounts_unavailable` | 503 | yes | yes | | [the error envelope](#the-error-envelope) | The service is unavailable. Try again shortly. |
| `address_hidden_by_proxy` | 422 | yes | no | `settingsapi` | [the error envelope](#the-error-envelope) | The proxy in front of the app hides the name it is opened by. Let it pass on the Host header, with its port, and save again. |
| `address_needs_number` | 422 | yes | no | `settingsapi` | [the error envelope](#the-error-envelope) | Open the app by its number in your network, and take the address away there. |
| `address_old_name_missing` | 422 | yes | no | `settingsapi` | [the error envelope](#the-error-envelope) | Keep the old address among the other names. Remove it once nobody opens the app by it. |
| `address_opened_elsewhere` | 422 | yes | no | `settingsapi` | [the error envelope](#the-error-envelope) | Open the app under the new address, and save it there. |
| `address_shuts_this_page` | 422 | yes | no | `settingsapi` | [the error envelope](#the-error-envelope) | Keep the name you opened this page by, or open the app by another one and remove it there. |
| `auth_assertion_failed` | 403 | no | no | | [the error envelope](#the-error-envelope) | The passkey could not be verified. |
| `auth_breach_check_unavailable` | 503 | yes | no | | [the error envelope](#the-error-envelope) | The password check is unavailable. Try again shortly. |
| `auth_busy` | 503 | no | no | | [the error envelope](#the-error-envelope) | The server is busy. Try again shortly. |
| `auth_ceremony_invalid` | 400 | no | no | | [the error envelope](#the-error-envelope) | The passkey request expired. Try again. |
| `auth_code_invalid` | 403 | no | no | | [the error envelope](#the-error-envelope) | That code is not right. |
| `auth_cross_origin` | 403 | yes | no | | [the error envelope](#the-error-envelope) | Cross-origin requests are refused. |
| `auth_duplicate_credential` | 409 | yes | no | | [the error envelope](#the-error-envelope) | That passkey is already registered. |
| `auth_forbidden` | 403 | no | yes | | [the error envelope](#the-error-envelope) | This action is not allowed. |
| `auth_https_required` | 403 | yes | yes | | [the error envelope](#the-error-envelope) | This needs HTTPS. |
| `auth_invalid_credentials` | 403 | no | no | | [the error envelope](#the-error-envelope) | The credentials are not valid. |
| `auth_key_invalid` | 401 | yes | yes | | [the error envelope](#the-error-envelope) | The API key is not valid. |
| `auth_key_label_taken` | 409 | yes | no | | [the error envelope](#the-error-envelope) | A key with this label already exists. |
| `auth_key_required` | 403 | yes | yes | | [the error envelope](#the-error-envelope) | This route needs an API key. |
| `auth_last_method` | 409 | no | no | | [the error envelope](#the-error-envelope) | The last sign-in method cannot be removed. |
| `auth_mixed_credentials` | 400 | yes | yes | | [the error envelope](#the-error-envelope) | Send one credential, a session cookie or an API key, not both. |
| `auth_not_discoverable` | 400 | yes | no | | [the error envelope](#the-error-envelope) | The authenticator did not create a passkey. |
| `auth_origin_refused` | 400 | yes | no | | [the error envelope](#the-error-envelope) | The request origin is refused. |
| `auth_passkeys_unavailable` | 400 | yes | no | | [the error envelope](#the-error-envelope) | Passkeys are not available. |
| `auth_password_owner_only` | 403 | yes | no | | [the error envelope](#the-error-envelope) | Only the owner may use a password here. |
| `auth_password_rejected` | 400 | yes | no | | [the error envelope](#the-error-envelope) | The password is not allowed. |
| `auth_recent_auth_required` | 403 | yes | yes | | [the error envelope](#the-error-envelope) | Confirm it is you to continue. |
| `auth_registration_closed` | 403 | yes | no | | [the error envelope](#the-error-envelope) | Sign-ups are closed. |
| `auth_registration_failed` | 400 | yes | no | | [the error envelope](#the-error-envelope) | The passkey could not be registered. |
| `auth_required` | 401 | yes | yes | | [the error envelope](#the-error-envelope) | Sign in to continue. |
| `auth_right_required` | 403 | yes | yes | | [the error envelope](#the-error-envelope) | A permission this needs is missing. |
| `auth_second_factor_required` | 403 | no | no | | [the error envelope](#the-error-envelope) | A second factor is required. |
| `auth_second_factor_unavailable` | 503 | no | no | | [the error envelope](#the-error-envelope) | The second factor cannot be checked right now. Try again later. |
| `auth_session_expired` | 401 | no | yes | | [the error envelope](#the-error-envelope) | Your session has ended. Sign in again. |
| `auth_setup_complete` | 409 | yes | no | | [the error envelope](#the-error-envelope) | Setup is already complete. |
| `auth_setup_refused` | 403 | yes | yes | | [the error envelope](#the-error-envelope) | Send the setup code that the app's command on the server prints. It works for one day, and the command prints a new one. After the setup, sign in instead. |
| `auth_setup_token_required` | 403 | yes | no | | [the error envelope](#the-error-envelope) | A setup token is required. |
| `auth_sso_only` | 403 | no | no | | [the error envelope](#the-error-envelope) | Use your organisation's sign-in. |
| `auth_task_required` | 403 | yes | no | | [the error envelope](#the-error-envelope) | Solve a task first, then send the same sign-in again with its proof. |
| `auth_token_invalid` | 403 | no | no | | [the error envelope](#the-error-envelope) | The link is not valid or has expired. |
| `auth_totp_disabled` | 403 | yes | no | | [the error envelope](#the-error-envelope) | Authenticator apps are turned off in this app. |
| `auth_unknown_credential` | 403 | no | no | | [the error envelope](#the-error-envelope) | That passkey is not registered. |
| `auth_unknown_right` | 400 | yes | no | | [the error envelope](#the-error-envelope) | This app has no such permission. |
| `auth_username_invalid` | 400 | yes | no | | [the error envelope](#the-error-envelope) | The username is not valid. |
| `auth_username_taken` | 409 | yes | no | | [the error envelope](#the-error-envelope) | The username is taken. |
| `backup_damaged` | 409 | yes | no | `backupapi` | [the error envelope](#the-error-envelope) | Choose another backup. This one cannot be read. |
| `backup_folder_closed` | 409 | yes | no | `backupapi` | [the error envelope](#the-error-envelope) | Let the app write into this folder, or choose another one. |
| `backup_folder_gone` | 409 | yes | no | `backupapi` | [the error envelope](#the-error-envelope) | Mount the folder for the backups again, or choose another one. |
| `backup_newer` | 409 | yes | no | `backupapi` | [the error envelope](#the-error-envelope) | Update the app to the version that made this backup, or choose another one. |
| `backup_not_agreed` | 409 | yes | no | `backupapi` | [the error envelope](#the-error-envelope) | Ask the person about what the reason names, and send in agreed what the asks of this backup have for it. |
| `backup_older` | 409 | yes | no | `backupapi` | [the error envelope](#the-error-envelope) | Only the version from before the update goes back to this state. Install it, and use the command on the server. |
| `backup_other_app` | 409 | yes | no | `backupapi` | [the error envelope](#the-error-envelope) | Choose a backup that this app has made. |
| `backup_recent` | 429 | yes | no | `backupapi` | [the error envelope](#the-error-envelope) | Use the backup that was made a moment ago, or wait for the time that is given. |
| `backup_running` | 409 | yes | no | `backupapi` | [the error envelope](#the-error-envelope) | Wait until it is done. The state of the backups says when. |
| `backup_unknown` | 404 | yes | no | `backupapi` | [the error envelope](#the-error-envelope) | Read the list and the state of the backups again. |
| `bad_body` | 400 | yes | yes | | [the error envelope](#the-error-envelope) | Fix the request body as the fields describe, then resend it. |
| `bad_query` | 400 | yes | no | | [the error envelope](#the-error-envelope) | Fix the query parameters as the fields describe, then resend the request. |
| `body_too_large` | 413 | yes | yes | | [the error envelope](#the-error-envelope) | Send a smaller request body. |
| `certificate_bad_path` | 422 | yes | no | | [the error envelope](#the-error-envelope) | Enter the full path, which begins with a slash and has no .. in it. |
| `certificate_expired` | 422 | yes | no | | [the error envelope](#the-error-envelope) | Let the program that renews the certificate run, and save again. |
| `certificate_half` | 422 | yes | no | | [the error envelope](#the-error-envelope) | Enter both files, the certificate and its key, or none. |
| `certificate_link_broken` | 422 | yes | no | | [the error envelope](#the-error-envelope) | It is a link to a file that the app cannot find. Mount the whole folder, for certbot /etc/letsencrypt. |
| `certificate_malformed` | 422 | yes | no | | [the error envelope](#the-error-envelope) | Choose a file in PEM form that holds the certificate, or a key without a password. |
| `certificate_mismatch` | 422 | yes | no | | [the error envelope](#the-error-envelope) | Choose the key that belongs to this certificate. For certbot these are fullchain.pem and privkey.pem. |
| `certificate_missing` | 422 | yes | no | | [the error envelope](#the-error-envelope) | Look whether the file is there and whether its folder is mounted into the app. |
| `certificate_no_host_name` | 422 | yes | no | | [the error envelope](#the-error-envelope) | Choose a certificate that names the app's address. |
| `certificate_not_yet_valid` | 422 | yes | no | | [the error envelope](#the-error-envelope) | Look whether the clock of the machine is right. |
| `certificate_unreadable` | 422 | yes | no | | [the error envelope](#the-error-envelope) | The app cannot read it. Look whether the app may read the file, whether it is a file of 1 MiB at most, and whether its share answers within ten seconds. |
| `command_not_found` | 422 | yes | no | | [the error envelope](#the-error-envelope) | The server has no program of this name. Give its full path, or install it in the container. |
| `cross_origin_refused` | 403 | yes | yes | | [the error envelope](#the-error-envelope) | Send the request from a page served by this server's own origin. |
| `cursor_invalid` | 400 | yes | yes | | [the error envelope](#the-error-envelope) | Read the list again from its first page, without a cursor. |
| `factors_owner_needs_one` | 422 | yes | no | `settingsapi` | [the error envelope](#the-error-envelope) | Let each owner set up an authenticator app first. A passkey does not work when the app is opened by a number. |
| `factors_yours_first` | 422 | yes | no | `settingsapi` | [the error envelope](#the-error-envelope) | Set up your own authenticator app first, then ask everybody for a second factor. |
| `folder_not_enterable` | 422 | yes | no | | [the error envelope](#the-error-envelope) | The user that the server runs as cannot enter this folder. Change its owner or its mode. |
| `folder_not_there` | 422 | yes | no | | [the error envelope](#the-error-envelope) | There is no such folder on the server. Give the full path of one that is mounted into the container. |
| `forwarded_proto_required` | 400 | yes | yes | | [the error envelope](#the-error-envelope) | Set the proxy to replace X-Forwarded-Proto with the scheme its client used, as exactly one field, and to take credentials only over its client's HTTPS. |
| `held_limit` | 429 | yes | yes | | [the error envelope](#the-error-envelope) | Wait for an open request or stream to end, then retry. |
| `host_not_allowed` | 403 | yes | yes | | [the error envelope](#the-error-envelope) | Use one of the server's configured host names. |
| `http11_required` | 426 | yes | yes | | [the error envelope](#the-error-envelope) | Retry over HTTP/1.1 or HTTP/2. |
| `idempotency_key_unsupported` | 400 | yes | yes | | [the error envelope](#the-error-envelope) | Resend without the Idempotency-Key header; this endpoint does not take one. |
| `if_match_invalid` | 400 | yes | yes | | [the error envelope](#the-error-envelope) | Send If-Match as the quoted tag a read of the row returned. |
| `if_match_required` | 428 | yes | yes | | [the error envelope](#the-error-envelope) | Read the row, then resend with If-Match set to the tag the read returned. |
| `internal_error` | 500 | no | no | | [the error envelope](#the-error-envelope) | The request may have run\: check its result before sending it again; if it fails again, report its request id. |
| `internal_not_run` | 500 | yes | yes | | [the error envelope](#the-error-envelope) | The server failed before running the request, and nothing ran. Retry it; if it fails again, report its request id. |
| `invalid_body` | 400 | yes | no | | [the error envelope](#the-error-envelope) | Fix the fields the error names, then send the request again. |
| `invalid_path` | 404 | yes | no | | [the error envelope](#the-error-envelope) | Check the path's values; nothing is served at them. |
| `loopback_only` | 403 | yes | yes | | [the error envelope](#the-error-envelope) | Call this endpoint from the server's own host. |
| `mail_busy` | 503 | yes | no | | [the error envelope](#the-error-envelope) | Too many mails wait to be sent. Try again in a few minutes. |
| `method_not_allowed` | 405 | no | no | | [the error envelope](#the-error-envelope) | Resend with a method the Allow header lists. |
| `non_canonical_path` | 400 | yes | yes | | [the error envelope](#the-error-envelope) | Resend the path exactly as the API documents it, with no empty, "." or ".." segment, written or percent-encoded, no percent-encoded "/" or "\\" inside a segment, and every byte but a letter, a digit and -.\_\~\!\$\&'()\*+,;=\:\@ percent-encoded. |
| `not_found` | 404 | yes | no | | [the error envelope](#the-error-envelope) | Check the path; nothing is served at it. |
| `outcome_unknown` | 502 | no | no | | [the error envelope](#the-error-envelope) | The request may have run. Read its result before you send it again. |
| `person_required` | 403 | yes | yes | | [the error envelope](#the-error-envelope) | This needs a person's signed-in session. |
| `provider_needs_address` | 422 | yes | no | `settingsapi` | [the error envelope](#the-error-envelope) | Give the app an address first. While the login service is on, keep it. |
| `rate_limited` | 429 | yes | yes | | [the error envelope](#the-error-envelope) | Wait for the Retry-After delay, then retry. |
| `reach_addresses_unread` | 422 | yes | no | | [the error envelope](#the-error-envelope) | The app cannot read the addresses of its machine at the moment. Try again. |
| `reach_certificate_needs_number` | 422 | yes | no | | [the error envelope](#the-error-envelope) | Open the app by its IP address, and change the certificate there. A browser that knows this name does not accept the app's own. |
| `reach_shuts_this_page` | 422 | yes | no | | [the error envelope](#the-error-envelope) | With this list your app would refuse the page you are on now. Keep the proxy that you came through in the list and let it send X-Forwarded-Proto, or open the app by its IP address, from a device that is no proxy, and change it there. |
| `right_missing` | 403 | yes | no | `settingsapi` | [the error envelope](#the-error-envelope) | Ask an administrator for the right that the message names. |
| `sealing_key_unavailable` | 503 | yes | yes | | [the error envelope](#the-error-envelope) | Wait for the server's sealing key to load, then retry. |
| `secret_in_the_open` | 422 | yes | no | `settingsapi` | [the error envelope](#the-error-envelope) | Leave this entry out\: its name is that of a secret, and it would stand in every backup as plain text. |
| `secret_without_key` | 503 | yes | no | `settingsapi` | [the error envelope](#the-error-envelope) | The app runs without a key it can use, so it keeps no password. Put its key file right and start it again, or begin with a new key when the file is lost for good. A change that brings no new password can be saved now. |
| `settings_file_breaks_rule` | 422 | yes | no | `settingsapi` | [the error envelope](#the-error-envelope) | Change what breaks the rule in the app that has written the file, and take a new file from there. |
| `settings_file_foreign` | 422 | yes | no | `settingsapi` | [the error envelope](#the-error-envelope) | Choose a file of settings that this app has written. |
| `settings_file_newer` | 422 | yes | no | `settingsapi` | [the error envelope](#the-error-envelope) | Update this app to the version that has written the file, or to a newer one. Then bring the file in. |
| `settings_file_too_old` | 422 | yes | no | `settingsapi` | [the error envelope](#the-error-envelope) | Bring the file into a version of this app that can still read it, and take it away from there as a new file. |
| `stale_version` | 412 | yes | no | | [the error envelope](#the-error-envelope) | Read the row again, reapply the change, and resend with the new tag. |
| `store_damaged` | 503 | yes | no | | [the error envelope](#the-error-envelope) | The server cannot read its data. Restore a backup, then send the request again. |
| `store_full` | 507 | yes | no | | [the error envelope](#the-error-envelope) | The disk with the server's data is full. Free some space on it, then send the request again. |
| `store_unavailable` | 503 | yes | no | | [the error envelope](#the-error-envelope) | Wait for the server's data store to open, then retry. |
| `terminal_close_unsaved` | 503 | no | no | `terminals` | [the error envelope](#the-error-envelope) | The terminal is closed. Check the server's storage, or it may come back at the next start. |
| `terminal_limit` | 409 | yes | no | `terminals` | [the error envelope](#the-error-envelope) | Close a terminal, then open this one again. |
| `terminal_not_ready` | 503 | yes | no | `terminals` | [the error envelope](#the-error-envelope) | Read the reason. With settings a person has to look at the settings first, with failed somebody has to repair the server, with any other try again after Retry-After. |
| `terminal_order_stale` | 409 | yes | no | `terminals` | [the error envelope](#the-error-envelope) | Read the list of terminals again\: the one to move in front of is gone. |
| `terminal_rate_limited` | 429 | yes | no | `terminals` | [the error envelope](#the-error-envelope) | Wait as long as Retry-After says, then open the terminal again. |
| `terminal_unknown` | 404 | yes | no | `terminals` | [the error envelope](#the-error-envelope) | Read the list of terminals again\: this one was closed or never existed. |
| `terminals_restoring` | 503 | yes | no | `terminals` | [the error envelope](#the-error-envelope) | Try again after Retry-After\: the server is bringing its saved terminals back. |
| `terminals_stopping` | 503 | yes | no | `terminals` | [the error envelope](#the-error-envelope) | Try again once the server has started again. |
| `unsupported_media_type` | 415 | yes | yes | | [the error envelope](#the-error-envelope) | Send the body as JSON, with Content-Type\: application/json. |
| `upload_over_cap` | 413 | no | no | | [the error envelope](#the-error-envelope) | The body went over its cap while the request ran, so part of it may have taken effect. Read the result, then send a smaller body. |
| `websocket_required` | 426 | yes | yes | | [the error envelope](#the-error-envelope) | Open a WebSocket at this address, over HTTP/1.1. |
| `wire_mismatch` | 409 | yes | yes | | [the error envelope](#the-error-envelope) | Reload the page, or update the program\: it was built for a version of the API this server does not have. |

## Shapes

### Shape `AccountView`

An answer may carry members not listed here; a client ignores them.

Members of AccountView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `address_confirmed` | boolean | yes | |
| `created_at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `display_name` | string | no | |
| `id` | integer | yes | `1` to `9007199254740991` |
| `oidc_linked` | boolean | yes | |
| `oidc_name` | string | no | |
| `owner` | boolean | yes | |
| `rights` | array of [`RightView`](#shape-rightview) or null | yes | |
| `username` | string | yes | |

### Shape `ActivityEntryView`

An answer may carry members not listed here; a client ignores them.

Members of ActivityEntryView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `added` | array of string | no | |
| `at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `browser_id` | string | no | |
| `by` | string | no | |
| `detail` | string | no | |
| `former_name` | string | no | |
| `ip` | string | no | |
| `key_id` | integer | no | `1` to `9007199254740991` |
| `key_suffix` | string | no | |
| `kind` | string | yes | |
| `label` | string | no | |
| `method` | string | no | |
| `new_browser` | boolean | no | |
| `occurred_at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `passkey_id` | integer | no | `1` to `9007199254740991` |
| `removed` | array of string | no | |
| `seq` | integer | yes | `1` to `9007199254740991` |
| `session_ids` | array of string | no | |
| `user_agent` | string | no | |

### Shape `ActivityView`

An answer may carry members not listed here; a client ignores them.

Members of ActivityView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `entries` | array of [`ActivityEntryView`](#shape-activityentryview) or null | yes | |
| `failed_tries` | array of [`FailedTriesView`](#shape-failedtriesview) or null | yes | |

### Shape `Address`

An answer may carry members not listed here; a client ignores them.

Members of Address

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `address` | string | yes | at most `267` bytes |
| `aliases` | array of string or null | yes | `0` to `32` items |

### Shape `AddressCodeRequest`

A member not listed here is refused.

Members of AddressCodeRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `code` | string | yes | |

### Shape `AddressInput`

A member not listed here is refused.

Members of AddressInput

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `address` | string | yes | at most `267` bytes |
| `aliases` | array of string or null | yes | `0` to `32` items |

### Shape `AddressRequest`

A member not listed here is refused.

Members of AddressRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `username` | string | yes | |

### Shape `AddressWaitingView`

An answer may carry members not listed here; a client ignores them.

Members of AddressWaitingView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `again_at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `ends_at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `failed` | boolean | yes | |
| `tries_left` | integer | yes | `0` to `9007199254740991` |
| `username` | string | yes | |

### Shape `Asked`

An answer may carry members not listed here; a client ignores them.

Members of Asked

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `asked` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |

### Shape `Attempt`

An answer may carry members not listed here; a client ignores them.

Members of Attempt

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `attempt` | string | yes | `1` to `255` bytes |
| `began` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `ended` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `failed` | [`Trouble`](#shape-trouble) | no | |
| `fields` | array of [`Fault`](#shape-fault) | no | |
| `run` | string | no | `1` to `255` bytes |
| `settings` | [`Imported`](#shape-imported) | no | |

### Shape `AuthenticationResponseJSON`

A member not listed here is refused.

Members of AuthenticationResponseJSON

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `authenticatorAttachment` | string | no | |
| `clientExtensionResults` | any JSON value | yes | |
| `id` | string | yes | |
| `rawId` | string | yes | |
| `response` | [`AuthenticatorAssertionResponseJSON`](#shape-authenticatorassertionresponsejson) | yes | |
| `type` | string | yes | |

### Shape `AuthenticatorAssertionResponseJSON`

A member not listed here is refused.

Members of AuthenticatorAssertionResponseJSON

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `authenticatorData` | string | yes | |
| `clientDataJSON` | string | yes | |
| `signature` | string | yes | |
| `userHandle` | string | no | |

### Shape `AuthenticatorAttestationResponseJSON`

A member not listed here is refused.

Members of AuthenticatorAttestationResponseJSON

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `attestationObject` | string | yes | |
| `authenticatorData` | string | no | |
| `clientDataJSON` | string | yes | |
| `publicKey` | string | no | |
| `publicKeyAlgorithm` | integer | no | `-2147483648` to `2147483647` |
| `transports` | array of string or null | no | |

### Shape `Back`

A member not listed here is refused.

Members of Back

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `agreed` | array of string or null | no | |
| `state` | string | yes | `1` to `255` bytes |
| `wish` | string | no | `16` to `64` bytes |

### Shape `BackupChange`

An answer may carry members not listed here; a client ignores them.

Members of BackupChange

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `asked` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `by` | string | yes | |
| `ended` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `file` | string | no | |
| `refused` | [`Outcome`](#shape-outcome) | no | |
| `run` | string | no | `1` to `255` bytes |
| `state` | string | no | `1` to `255` bytes |
| `wish` | string | no | `16` to `64` bytes |

### Shape `BackupCondition`

Type\: one of `"backup_folder_gone"`, `"backup_failed"`, `"backup_late"`, `"backup_old_stay"`

### Shape `BrowserView`

An answer may carry members not listed here; a client ignores them.

Members of BrowserView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `current` | boolean | yes | |
| `first_used` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `id` | string | yes | |
| `last_ip` | string | no | |
| `last_used` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `signed_in` | boolean | yes | |
| `user_agent` | string | no | |

### Shape `CeremonyResponse`

An answer may carry members not listed here; a client ignores them.

Members of CeremonyResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `ceremony` | string | yes | |
| `public_key` | any JSON value | yes | |

### Shape `Change`

An answer may carry members not listed here; a client ignores them.

Members of Change

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `by` | string | yes | |
| `fields` | array of string or null | yes | |
| `id` | string | yes | |
| `section` | string | yes | |

### Shape `ChangedTable`

An answer may carry members not listed here; a client ignores them.

Members of ChangedTable

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `added` | integer | yes | `0` to `9007199254740991` |
| `name` | string | yes | |
| `removed` | integer | yes | `0` to `9007199254740991` |

### Shape `Checked`

An answer may carry members not listed here; a client ignores them.

Members of Checked

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `fields` | map of string to [`CheckedField`](#shape-checkedfield) or null | yes | |
| `warnings` | array of [`CheckedWarning`](#shape-checkedwarning) or null | yes | |

### Shape `CheckedField`

An answer may carry members not listed here; a client ignores them.

Members of CheckedField

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `closed` | array of [`ClosedValue`](#shape-closedvalue) | no | |
| `code` | string | no | |
| `range` | [`EnvelopeRange`](#shape-enveloperange) | no | |

### Shape `CheckedFile`

An answer may carry members not listed here; a client ignores them.

Members of CheckedFile

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `absent` | array of string or null | yes | |
| `after` | map of string to any JSON value or null | yes | |
| `changed` | map of string to array of string or null or null | yes | |
| `fields` | map of string to [`CheckedField`](#shape-checkedfield) or null | yes | |
| `kept` | array of string or null | yes | |
| `secrets_missing` | array of string or null | yes | |
| `sections` | array of string or null | yes | |
| `tables` | array of [`ChangedTable`](#shape-changedtable) or null | yes | |
| `tag` | string | yes | |
| `unknown` | map of string to integer or null | yes | |
| `warnings` | array of [`CheckedWarning`](#shape-checkedwarning) or null | yes | |

### Shape `CheckedWarning`

An answer may carry members not listed here; a client ignores them.

Members of CheckedWarning

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `code` | string | yes | |
| `count` | integer | no | `-2147483648` to `2147483647` |
| `field` | string | no | |
| `oldest_at` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |

### Shape `ClosedValue`

An answer may carry members not listed here; a client ignores them.

Members of ClosedValue

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `code` | string | yes | |
| `value` | any JSON value | yes | |

### Shape `Code`

An answer may carry members not listed here; a client ignores them.

Members of Code

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `facts` | array of [`FactSpec`](#shape-factspec) or null | yes | |
| `level` | [`Level`](#shape-level) | yes | |
| `meaning` | string | yes | |
| `name` | string | yes | |
| `seen` | boolean | yes | |
| `subject` | string | no | |
| `urgent` | boolean | yes | |

### Shape `CodeRequest`

A member not listed here is refused.

Members of CodeRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `code` | string | yes | |
| `ticket` | string | yes | |

### Shape `Condition`

An answer may carry members not listed here; a client ignores them.

Members of Condition

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `code` | [`ConditionCode`](#shape-conditioncode) | yes | |
| `facts` | [`Facts`](#shape-facts) | no | |
| `id` | string | yes | |
| `level` | [`Level`](#shape-level) | yes | |
| `seen` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `since` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |

### Shape `ConditionCode`

Type\: one of `"store_unavailable"`, `"settings_unconfirmed"`, `"settings_invalid"`, `"second_factor_off"`, `"second_factor_off_outside"`, `"key_file_missing"`, `"key_file_foreign"`, `"key_file_older"`, `"key_file_unusable"`, `"key_file_gone"`, `"store_end_unknown"`, `"store_gone"`, `"store_damaged"`, `"store_saves_failing"`, `"store_limit_reached"`, `"store_limit_near"`, `"store_disk_low"`, `"store_log_long"`, `"backup_folder_gone"`, `"backup_failed"`, `"backup_late"`, `"backup_old_stay"`, `"tls_root_expiring"`, `"tls_reissue_failed"`, `"tls_leaf_file_unwritten"`, `"tls_candidate_root_invalid"`, `"tls_files_failing"`, `"tls_files_expiring"`, `"trusted_proxies_refused"`, `"trusted_proxies_unverifiable"`, `"host_list_refused"`, `"host_list_empty"`, `"host_setting_refused"`, or a value a later version adds

### Shape `CreatedTerminal`

An answer may carry members not listed here; a client ignores them.

Members of CreatedTerminal

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `alias` | string | yes | |
| `id` | string | yes | exactly `16` bytes |

### Shape `CredentialParameter`

An answer may carry members not listed here; a client ignores them.

Members of CredentialParameter

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `alg` | integer | yes | `-2147483648` to `2147483647` |
| `type` | string | yes | |

### Shape `CredentialSetResponse`

An answer may carry members not listed here; a client ignores them.

Members of CredentialSetResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `recovery_code` | string | no | |

### Shape `CurrentSessionView`

An answer may carry members not listed here; a client ignores them.

Members of CurrentSessionView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `absolute_deadline` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `auth_time` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `id` | string | yes | |
| `idle_deadline` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `method` | string | yes | |
| `step_up_time` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `trusted_device` | boolean | yes | |

### Shape `Effect`

Type\: one of `"deletes"`, `"trusts"`, `"shares"`, `"starts"`

### Shape `EnrolledResponse`

An answer may carry members not listed here; a client ignores them.

Members of EnrolledResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `recovery_code` | string | no | |
| `session_id` | string | yes | |
| `user` | [`AccountView`](#shape-accountview) | yes | |

### Shape `EnrolmentOutcome`

An answer may carry members not listed here; a client ignores them.

Members of EnrolmentOutcome

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `credential_set` | [`CredentialSetResponse`](#shape-credentialsetresponse) | no | |
| `recovery_code` | string | no | |
| `signed_in` | [`EnrolledResponse`](#shape-enrolledresponse) | no | |
| `waiting_approval` | boolean | no | |

### Shape `Envelope`

An answer may carry members not listed here; a client ignores them.

Members of Envelope

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `code` | string | yes | |
| `detail` | any JSON value | no | |
| `fields` | array of [`EnvelopeField`](#shape-envelopefield) | no | |
| `message` | string | yes | |
| `reason` | string | no | |
| `remediation` | string | yes | |
| `request_id` | string | yes | |
| `retry_after_ms` | integer | no | `0` to `9007199254740991` |
| `upstream` | [`Upstream`](#shape-upstream) | no | |

### Shape `EnvelopeField`

An answer may carry members not listed here; a client ignores them.

Members of EnvelopeField

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `code` | string | yes | |
| `message` | string | yes | |
| `path` | string | yes | |
| `range` | [`EnvelopeRange`](#shape-enveloperange) | no | |

### Shape `EnvelopeRange`

An answer may carry members not listed here; a client ignores them.

Members of EnvelopeRange

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `max` | integer | no | `-9007199254740991` to `9007199254740991` |
| `min` | integer | no | `-9007199254740991` to `9007199254740991` |
| `of` | [`RangeUnit`](#shape-rangeunit) | yes | |

### Shape `FactKind`

Type\: one of `"number"`, `"text"`, `"instant"`

### Shape `FactSpec`

An answer may carry members not listed here; a client ignores them.

Members of FactSpec

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `kind` | [`FactKind`](#shape-factkind) | yes | |
| `meaning` | string | yes | |
| `name` | string | yes | |
| `optional` | boolean | no | |
| `reading` | boolean | no | |
| `values` | array of string | no | |

### Shape `FactorRemovalRequest`

A member not listed here is refused.

Members of FactorRemovalRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `assertion` | any JSON value | no | |
| `ceremony` | string | no | |
| `code` | string | no | |
| `end_other_sessions` | boolean | no | |

### Shape `Factors`

An answer may carry members not listed here; a client ignores them.

Members of Factors

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `owner_passwords_only` | boolean | yes | |
| `refuse_breached` | boolean | yes | |
| `second_factor` | boolean | yes | |

### Shape `FactorsInput`

A member not listed here is refused.

Members of FactorsInput

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `owner_passwords_only` | boolean | yes | |
| `refuse_breached` | boolean | yes | |
| `second_factor` | boolean | yes | |

### Shape `Facts`

Type\: map of string to any JSON value

### Shape `FailedTriesView`

An answer may carry members not listed here; a client ignores them.

Members of FailedTriesView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `count` | integer | yes | `0` to `9007199254740991` |
| `last_at` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `locked` | boolean | yes | |
| `method` | string | yes | |
| `wait_until` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |

### Shape `Fault`

An answer may carry members not listed here; a client ignores them.

Members of Fault

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `code` | string | yes | |
| `path` | string | yes | |
| `range` | [`EnvelopeRange`](#shape-enveloperange) | no | |

### Shape `File`

An answer may carry members not listed here; a client ignores them.

Members of File

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `bytes` | integer | yes | `0` to `9007199254740991` |
| `file` | string | yes | |
| `name` | string | yes | |

### Shape `Folder`

An answer may carry members not listed here; a client ignores them.

Members of Folder

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `folder` | string | yes | at most `255` bytes |
| `same_disk` | boolean | yes | |

### Shape `Folders`

An answer may carry members not listed here; a client ignores them.

Members of Folders

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `chosen` | string | no | at most `255` bytes |
| `folders` | array of [`Folder`](#shape-folder) or null | yes | |
| `gone` | boolean | yes | |

### Shape `GeneralSettings`

An answer may carry members not listed here; a client ignores them.

Members of GeneralSettings

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `time_zone` | string | yes | at most `64` bytes |

### Shape `GeneralSettingsInput`

A member not listed here is refused.

Members of GeneralSettingsInput

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `time_zone` | string | yes | at most `64` bytes |

### Shape `Imported`

An answer may carry members not listed here; a client ignores them.

Members of Imported

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `absent` | array of string or null | yes | |
| `changed` | map of string to array of string or null or null | yes | |
| `kept` | array of string or null | yes | |
| `secrets_missing` | array of string or null | yes | |
| `sections` | array of string or null | yes | |
| `unknown` | map of string to integer or null | yes | |

### Shape `KeyCreatedResponse`

An answer may carry members not listed here; a client ignores them.

Members of KeyCreatedResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `details` | [`KeyView`](#shape-keyview) | yes | |
| `key` | string | yes | |

### Shape `KeyRightsRequest`

A member not listed here is refused.

Members of KeyRightsRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `rights` | array of string or null | yes | |

### Shape `KeyView`

An answer may carry members not listed here; a client ignores them.

Members of KeyView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `created_at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `expires_at` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `id` | integer | yes | `1` to `9007199254740991` |
| `label` | string | yes | |
| `last_used_at` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `lineage_ids` | array of integer or null | yes | |
| `parent_key_id` | integer | no | `1` to `9007199254740991` |
| `paused` | boolean | yes | |
| `paused_above` | boolean | yes | |
| `prefix` | string | yes | |
| `previous_until` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `rights` | array of [`RightView`](#shape-rightview) or null | yes | |
| `suffix` | string | yes | |
| `user_id` | integer | yes | `1` to `9007199254740991` |
| `username` | string | no | |

### Shape `Level`

Type\: one of `"problem"`, `"warning"`

### Shape `List_Change`

An answer may carry members not listed here; a client ignores them.

Members of List\_Change

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `items` | array of [`Change`](#shape-change) or null | yes | |
| `next_cursor` | string | no | |
| `offset` | integer | yes | `0` to `999999999999999` |
| `prev_cursor` | string | no | |
| `total` | integer | yes | `0` to `999999999999999` |

### Shape `ListsWord`

An answer may carry members not listed here; a client ignores them.

Members of ListsWord

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `at` | map of string to string or null | yes | |

### Shape `Log`

An answer may carry members not listed here; a client ignores them.

Members of Log

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `level` | [`LogLevel`](#shape-loglevel) | yes | |

### Shape `LogActorView`

An answer may carry members not listed here; a client ignores them.

Members of LogActorView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `key_id` | integer | no | `1` to `9007199254740991` |
| `key_suffix` | string | no | |
| `label` | string | no | |
| `out_of_band` | string | no | |
| `session_id` | string | no | |
| `user_agent` | string | no | |
| `user_id` | integer | no | `1` to `9007199254740991` |
| `username` | string | no | |

### Shape `LogClassView`

An answer may carry members not listed here; a client ignores them.

Members of LogClassView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `class` | string | yes | |
| `count` | integer | yes | `0` to `9007199254740991` |
| `evicted` | integer | yes | `0` to `9007199254740991` |

### Shape `LogEntryView`

An answer may carry members not listed here; a client ignores them.

Members of LogEntryView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `actor` | [`LogActorView`](#shape-logactorview) | yes | |
| `added` | array of string | no | |
| `at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `browser_id` | string | no | |
| `class` | string | yes | |
| `detail` | string | no | |
| `former_name` | string | no | |
| `ip` | string | no | |
| `key_id` | integer | no | `1` to `9007199254740991` |
| `kind` | string | yes | |
| `method` | string | no | |
| `new_browser` | boolean | no | |
| `occurred_at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `passkey_id` | integer | no | `1` to `9007199254740991` |
| `previous_sso_mode` | string | no | at most `32` bytes |
| `removed` | array of string | no | |
| `seq` | integer | yes | `1` to `9007199254740991` |
| `session_ids` | array of string | no | |
| `sso_mode` | string | no | at most `32` bytes |
| `user_id` | integer | no | `1` to `9007199254740991` |
| `username` | string | no | |

### Shape `LogInput`

A member not listed here is refused.

Members of LogInput

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `level` | [`LogLevel`](#shape-loglevel) | yes | |

### Shape `LogLevel`

Type\: one of `"debug"`, `"info"`, `"warn"`, `"error"`

### Shape `LogOrder`

Type\: one of `"-seq"`, `"seq"`

### Shape `LoginRequest`

A member not listed here is refused.

Members of LoginRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `password` | string | yes | |
| `solved_task` | string | no | |
| `username` | string | yes | |

### Shape `LoginTaskResponse`

An answer may carry members not listed here; a client ignores them.

Members of LoginTaskResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `task` | string | yes | |

### Shape `Marked`

A member not listed here is refused.

Members of Marked

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `code` | string | yes | `1` to `64` bytes |
| `id` | string | yes | at most `1024` bytes |
| `mark` | string | yes | at most `255` bytes |

### Shape `MeResponse`

An answer may carry members not listed here; a client ignores them.

Members of MeResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `address_waiting` | [`AddressWaitingView`](#shape-addresswaitingview) | no | |
| `can_link_oidc` | boolean | yes | |
| `mail` | boolean | yes | |
| `methods` | [`MethodsView`](#shape-methodsview) | yes | |
| `owner` | boolean | yes | |
| `session` | [`CurrentSessionView`](#shape-currentsessionview) | yes | |
| `single_user` | boolean | yes | |
| `sso_only` | boolean | yes | |
| `user` | [`AccountView`](#shape-accountview) | yes | |

### Shape `MethodsView`

An answer may carry members not listed here; a client ignores them.

Members of MethodsView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `locks` | array of string or null | yes | |
| `oidc_available` | boolean | yes | |
| `oidc_linked` | boolean | yes | |
| `passkey_count` | integer | yes | `0` to `9007199254740991` |
| `passkeys_available` | boolean | yes | |
| `password` | boolean | yes | |
| `recovery_code` | boolean | yes | |
| `second_factor_held` | boolean | yes | |
| `step_up` | array of string or null | yes | |
| `step_up_with_code` | boolean | yes | |
| `totp` | [`TOTPView`](#shape-totpview) | yes | |

### Shape `Move`

A member not listed here is refused.

Members of Move

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `folder` | string | yes | at most `255` bytes |

### Shape `Muted`

An answer may carry members not listed here; a client ignores them.

Members of Muted

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `refused` | array of [`Which`](#shape-which) or null | yes | |

### Shape `NameRequest`

A member not listed here is refused.

Members of NameRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `name` | string | yes | |

### Shape `NeedLevel`

Type\: one of `"broken"`, `"decide"`, `"stale"`

### Shape `NeedList`

An answer may carry members not listed here; a client ignores them.

Members of NeedList

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `counts` | map of string to map of string to integer or null | no | |
| `counts_more` | array of string | no | |
| `items` | array of [`NeedRow`](#shape-needrow) or null | yes | |
| `next_cursor` | string | no | |
| `offset` | integer | yes | `0` to `999999999999999` |
| `prev_cursor` | string | no | |
| `total` | integer | yes | `0` to `999999999999999` |

### Shape `NeedRow`

An answer may carry members not listed here; a client ignores them.

Members of NeedRow

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `code` | [`ConditionCode`](#shape-conditioncode) | yes | |
| `facts` | [`Facts`](#shape-facts) | no | |
| `id` | string | yes | at most `1024` bytes |
| `level` | [`NeedLevel`](#shape-needlevel) | yes | |
| `mark` | string | yes | at most `255` bytes |
| `muted_at` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `muted_by` | string | no | |
| `muted_until` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `new` | boolean | yes | |
| `since` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |

### Shape `NewKeyRequest`

A member not listed here is refused.

Members of NewKeyRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `expires_in_days` | integer | no | `0` to `9007199254740991` |
| `label` | string | yes | |
| `rights` | array of string or null | yes | |

### Shape `NewTerminal`

A member not listed here is refused.

Members of NewTerminal

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `id` | string | yes | exactly `16` bytes |
| `if_none` | boolean | no | |

### Shape `NoSecrets`

A member not listed here is refused.

### Shape `NotReadyReason`

Type\: one of `"starting"`, `"installing"`, `"retrying"`, `"settings"`, `"failed"`, or a value a later version adds

### Shape `Outcome`

Type\: one of `"too_late"`, `"cut_short"`, `"unknown"`, `"newer"`, `"older"`, `"damaged"`, `"foreign"`, `"today_unreadable"`, `"no_room"`, `"folder_gone"`, `"withdrawn"`, `"failed"`

### Shape `PasskeyCapabilities`

An answer may carry members not listed here; a client ignores them.

Members of PasskeyCapabilities

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `pubKeyCredParams` | array of [`CredentialParameter`](#shape-credentialparameter) or null | yes | |

### Shape `PasskeyEndpointsResponse`

An answer may carry members not listed here; a client ignores them.

Members of PasskeyEndpointsResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `capabilities` | [`PasskeyCapabilities`](#shape-passkeycapabilities) | no | |
| `enroll` | string | no | |
| `manage` | string | no | |

### Shape `PasskeyRegisteredResponse`

An answer may carry members not listed here; a client ignores them.

Members of PasskeyRegisteredResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `passkey` | [`PasskeyView`](#shape-passkeyview) | yes | |
| `recovery_code` | string | no | |

### Shape `PasskeySignalAccepted`

An answer may carry members not listed here; a client ignores them.

Members of PasskeySignalAccepted

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `allAcceptedCredentialIds` | array of string or null | yes | |
| `rpId` | string | yes | |
| `userId` | string | yes | |

### Shape `PasskeySignalUser`

An answer may carry members not listed here; a client ignores them.

Members of PasskeySignalUser

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `displayName` | string | yes | |
| `name` | string | yes | |
| `rpId` | string | yes | |
| `userId` | string | yes | |

### Shape `PasskeySignals`

An answer may carry members not listed here; a client ignores them.

Members of PasskeySignals

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `allAcceptedCredentials` | [`PasskeySignalAccepted`](#shape-passkeysignalaccepted) | yes | |
| `currentUserDetails` | [`PasskeySignalUser`](#shape-passkeysignaluser) | yes | |

### Shape `PasskeySignedInResponse`

An answer may carry members not listed here; a client ignores them.

Members of PasskeySignedInResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `clone_warning` | boolean | no | |
| `session_id` | string | yes | |
| `user` | [`AccountView`](#shape-accountview) | yes | |

### Shape `PasskeyStepOutcome`

An answer may carry members not listed here; a client ignores them.

Members of PasskeyStepOutcome

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `pending` | [`Pending`](#shape-pending) | no | |
| `signed_in` | [`PasskeySignedInResponse`](#shape-passkeysignedinresponse) | no | |

### Shape `PasskeyView`

An answer may carry members not listed here; a client ignores them.

Members of PasskeyView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `attachment` | string | no | |
| `backed_up` | boolean | yes | |
| `backup_eligible` | boolean | yes | |
| `clone_warning` | boolean | no | |
| `created_at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `id` | integer | yes | `1` to `9007199254740991` |
| `last_used_at` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `name` | string | yes | |
| `removable` | boolean | yes | |
| `rp_id` | string | yes | |
| `transports` | array of string | no | |

### Shape `PasswordChangeRequest`

A member not listed here is refused.

Members of PasswordChangeRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `current_password` | string | no | |
| `keep_keys` | boolean | no | |
| `password` | string | yes | |

### Shape `PasswordForgotRequest`

A member not listed here is refused.

Members of PasswordForgotRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `username` | string | yes | |

### Shape `PasswordLengthView`

An answer may carry members not listed here; a client ignores them.

Members of PasswordLengthView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `max` | integer | yes | `0` to `9007199254740991` |
| `min` | integer | yes | `0` to `9007199254740991` |

### Shape `PasswordRemoveRequest`

A member not listed here is refused.

Members of PasswordRemoveRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `current_password` | string | yes | |

### Shape `PasswordRequest`

A member not listed here is refused.

Members of PasswordRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `code` | string | no | |
| `password` | string | yes | |

### Shape `Past`

An answer may carry members not listed here; a client ignores them.

Members of Past

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `by` | [`Replacer`](#shape-replacer) | yes | |
| `files` | array of string or null | yes | |
| `refused` | [`Refused`](#shape-refused) | no | |
| `state` | string | yes | `1` to `255` bytes |
| `until` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |

### Shape `Pending`

An answer may carry members not listed here; a client ignores them.

Members of Pending

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `by_link` | [`PendingByLink`](#shape-pendingbylink) | no | |
| `methods` | array of string or null | yes | |
| `next` | string | yes | |
| `recovered` | boolean | no | |
| `ticket` | string | yes | |

### Shape `PendingByLink`

An answer may carry members not listed here; a client ignores them.

Members of PendingByLink

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `api_keys` | integer | yes | `0` to `9007199254740991` |
| `invites` | integer | yes | `0` to `9007199254740991` |
| `username` | string | yes | |

### Shape `PendingTOTPBeginResponse`

An answer may carry members not listed here; a client ignores them.

Members of PendingTOTPBeginResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `text` | string | yes | |
| `uri` | string | yes | |

### Shape `ProfileRequest`

A member not listed here is refused.

Members of ProfileRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `display_name` | string | yes | |

### Shape `RangeUnit`

Type\: one of `"value"`, `"characters"`, `"bytes"`, `"items"`

### Shape `Reach`

An answer may carry members not listed here; a client ignores them.

Members of Reach

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `certificate_path` | string | yes | at most `4095` bytes |
| `key_path` | string | yes | at most `4095` bytes |
| `monitoring_names` | array of string or null | yes | `0` to `64` items |
| `trusted_proxies` | array of string or null | yes | `0` to `64` items |

### Shape `ReachInput`

A member not listed here is refused.

Members of ReachInput

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `certificate_path` | string | yes | at most `4095` bytes |
| `key_path` | string | yes | at most `4095` bytes |
| `monitoring_names` | array of string or null | yes | `0` to `64` items |
| `trusted_proxies` | array of string or null | yes | `0` to `64` items |

### Shape `RecoveryCodeIssuedResponse`

An answer may carry members not listed here; a client ignores them.

Members of RecoveryCodeIssuedResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `recovery_code` | string | no | |

### Shape `RecoveryCodeResponse`

An answer may carry members not listed here; a client ignores them.

Members of RecoveryCodeResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `recovery_code` | string | yes | |

### Shape `Refused`

Type\: one of `"backup_newer"`, `"backup_older"`, `"backup_damaged"`, `"backup_other_app"`

### Shape `RegistrationResponseJSON`

A member not listed here is refused.

Members of RegistrationResponseJSON

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `authenticatorAttachment` | string | no | |
| `clientExtensionResults` | any JSON value | yes | |
| `id` | string | yes | |
| `rawId` | string | yes | |
| `response` | [`AuthenticatorAttestationResponseJSON`](#shape-authenticatorattestationresponsejson) | yes | |
| `type` | string | yes | |

### Shape `Replaced`

An answer may carry members not listed here; a client ignores them.

Members of Replaced

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `states` | array of [`Past`](#shape-past) or null | yes | |
| `unread` | boolean | yes | |

### Shape `Replacer`

Type\: one of `"update"`, `"restore"`, `"back"`, `"reset"`

### Shape `Restore`

A member not listed here is refused.

Members of Restore

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `agreed` | array of string or null | no | |
| `files` | array of string | no | `1` to `100` items |
| `run` | string | yes | `1` to `255` bytes |
| `wish` | string | no | `16` to `64` bytes |

### Shape `Right`

An answer may carry members not listed here; a client ignores them.

Members of Right

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `allows` | string | yes | |
| `label` | string | yes | |
| `name` | string | yes | |
| `warning` | boolean | no | |

### Shape `RightView`

An answer may carry members not listed here; a client ignores them.

Members of RightView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `counts` | boolean | yes | |
| `name` | string | yes | |

### Shape `Run`

An answer may carry members not listed here; a client ignores them.

Members of Run

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `asks` | array of string or null | yes | |
| `by` | string | yes | |
| `counts` | map of string to integer or null | yes | |
| `files` | array of [`File`](#shape-file) or null | yes | |
| `made` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `missing` | array of string or null | yes | |
| `refused` | [`Refused`](#shape-refused) | no | |
| `run` | string | yes | `1` to `255` bytes |
| `unchanged_since` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `version` | string | yes | |
| `why` | [`Why`](#shape-why) | yes | |
| `without` | array of string or null | yes | |

### Shape `Runs`

An answer may carry members not listed here; a client ignores them.

Members of Runs

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `others_can_change` | boolean | yes | |
| `others_can_read` | boolean | yes | |
| `runs` | array of [`Run`](#shape-run) or null | yes | |
| `same_disk` | boolean | yes | |

### Shape `Save_Address_NoSecrets`

A member not listed here is refused.

Members of Save\_Address\_NoSecrets

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `clear` | array of string or null | no | |
| `secrets` | [`NoSecrets`](#shape-nosecrets) | no | |
| `value` | [`AddressInput`](#shape-addressinput) | yes | |

### Shape `Save_Factors_NoSecrets`

A member not listed here is refused.

Members of Save\_Factors\_NoSecrets

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `clear` | array of string or null | no | |
| `secrets` | [`NoSecrets`](#shape-nosecrets) | no | |
| `value` | [`FactorsInput`](#shape-factorsinput) | yes | |

### Shape `Save_GeneralSettings_NoSecrets`

A member not listed here is refused.

Members of Save\_GeneralSettings\_NoSecrets

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `clear` | array of string or null | no | |
| `secrets` | [`NoSecrets`](#shape-nosecrets) | no | |
| `value` | [`GeneralSettingsInput`](#shape-generalsettingsinput) | yes | |

### Shape `Save_Log_NoSecrets`

A member not listed here is refused.

Members of Save\_Log\_NoSecrets

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `clear` | array of string or null | no | |
| `secrets` | [`NoSecrets`](#shape-nosecrets) | no | |
| `value` | [`LogInput`](#shape-loginput) | yes | |

### Shape `Save_Reach_NoSecrets`

A member not listed here is refused.

Members of Save\_Reach\_NoSecrets

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `clear` | array of string or null | no | |
| `secrets` | [`NoSecrets`](#shape-nosecrets) | no | |
| `value` | [`ReachInput`](#shape-reachinput) | yes | |

### Shape `Save_Settings_NoSecrets`

A member not listed here is refused.

Members of Save\_Settings\_NoSecrets

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `clear` | array of string or null | no | |
| `secrets` | [`NoSecrets`](#shape-nosecrets) | no | |
| `value` | [`SettingsInput`](#shape-settingsinput) | yes | |

### Shape `Save_Shell_NoSecrets`

A member not listed here is refused.

Members of Save\_Shell\_NoSecrets

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `clear` | array of string or null | no | |
| `secrets` | [`NoSecrets`](#shape-nosecrets) | no | |
| `value` | [`ShellInput`](#shape-shellinput) | yes | |

### Shape `Save_Stay_NoSecrets`

A member not listed here is refused.

Members of Save\_Stay\_NoSecrets

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `clear` | array of string or null | no | |
| `secrets` | [`NoSecrets`](#shape-nosecrets) | no | |
| `value` | [`StayInput`](#shape-stayinput) | yes | |

### Shape `Save_Tabs_NoSecrets`

A member not listed here is refused.

Members of Save\_Tabs\_NoSecrets

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `clear` | array of string or null | no | |
| `secrets` | [`NoSecrets`](#shape-nosecrets) | no | |
| `value` | [`TabsInput`](#shape-tabsinput) | yes | |

### Shape `Save_Terminals_NoSecrets`

A member not listed here is refused.

Members of Save\_Terminals\_NoSecrets

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `clear` | array of string or null | no | |
| `secrets` | [`NoSecrets`](#shape-nosecrets) | no | |
| `value` | [`TerminalsInput`](#shape-terminalsinput) | yes | |

### Shape `Saved`

An answer may carry members not listed here; a client ignores them.

Members of Saved

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `by` | string | yes | |

### Shape `SecondFactorProof`

A member not listed here is refused.

Members of SecondFactorProof

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `assertion` | any JSON value | no | |
| `ceremony` | string | no | |
| `code` | string | no | |

### Shape `SecretState`

Type\: one of `"not_set"`, `"usable"`, `"again"`

### Shape `SectionEffect`

An answer may carry members not listed here; a client ignores them.

Members of SectionEffect

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `effect` | [`Effect`](#shape-effect) | yes | |
| `fields` | array of string or null | yes | |

### Shape `SectionLoss`

An answer may carry members not listed here; a client ignores them.

Members of SectionLoss

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `count` | integer | yes | `-2147483648` to `2147483647` |
| `field` | string | yes | |
| `oldest_at` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |

### Shape `SectionState`

An answer may carry members not listed here; a client ignores them.

Members of SectionState

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `deletes` | array of [`SectionLoss`](#shape-sectionloss) | no | |
| `effects` | array of [`SectionEffect`](#shape-sectioneffect) or null | yes | |
| `invalid` | boolean | yes | |
| `name` | string | yes | |
| `offered` | boolean | yes | |
| `saved` | [`Saved`](#shape-saved) | no | |
| `secret_missing` | boolean | yes | |
| `title` | string | yes | |

### Shape `Sections`

An answer may carry members not listed here; a client ignores them.

Members of Sections

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `confirmed` | boolean | no | |
| `missing` | array of array of string or null or null | yes | |
| `sections` | array of [`SectionState`](#shape-sectionstate) or null | yes | |
| `tag` | string | no | |
| `waits` | array of [`Effect`](#shape-effect) | no | |

### Shape `SecurityLogView`

An answer may carry members not listed here; a client ignores them.

Members of SecurityLogView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `classes` | array of [`LogClassView`](#shape-logclassview) or null | yes | |
| `entries` | array of [`LogEntryView`](#shape-logentryview) or null | yes | |

### Shape `SessionRenewedResponse`

An answer may carry members not listed here; a client ignores them.

Members of SessionRenewedResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `next_ms` | integer | yes | `0` to `9007199254740991` |
| `renewed` | boolean | yes | |

### Shape `SessionView`

An answer may carry members not listed here; a client ignores them.

Members of SessionView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `absolute_deadline` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `auth_time` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `browser_id` | string | no | |
| `created_at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `current` | boolean | yes | |
| `id` | string | yes | |
| `idle_deadline` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `label` | string | no | |
| `last_activity` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `last_ip` | string | no | |
| `method` | string | yes | |
| `step_up_time` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `trusted_device` | boolean | yes | |
| `user_agent` | string | no | |

### Shape `SetPasskeyBeginRequest`

A member not listed here is refused.

Members of SetPasskeyBeginRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `keep_keys` | boolean | no | |
| `ticket` | string | yes | |

### Shape `SetPasswordRequest`

A member not listed here is refused.

Members of SetPasswordRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `keep_keys` | boolean | no | |
| `password` | string | yes | |
| `ticket` | string | yes | |

### Shape `Settings`

An answer may carry members not listed here; a client ignores them.

Members of Settings

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `by_hand` | integer | yes | `0` to `1000` |
| `by_key` | integer | yes | `0` to `1000` |
| `hour` | integer | yes | `0` to `23` |
| `nightly` | integer | yes | `0` to `1000` |

### Shape `SettingsInput`

A member not listed here is refused.

Members of SettingsInput

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `by_hand` | integer | yes | `0` to `1000` |
| `by_key` | integer | yes | `0` to `1000` |
| `hour` | integer | yes | `0` to `23` |
| `nightly` | integer | yes | `0` to `1000` |

### Shape `SettingsOf`

A member not listed here is refused.

Members of SettingsOf

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `agreed` | array of string or null | no | |
| `run` | string | yes | `1` to `255` bytes |

### Shape `SetupPasswordRequest`

A member not listed here is refused.

Members of SetupPasswordRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `password` | string | yes | |
| `setup_choice` | any JSON value | no | |
| `token` | string | no | |
| `username` | string | yes | |

### Shape `Shell`

An answer may carry members not listed here; a client ignores them.

Members of Shell

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `command` | string | yes | at most `4096` bytes |
| `folder` | string | yes | at most `4096` bytes |

### Shape `ShellInput`

A member not listed here is refused.

Members of ShellInput

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `command` | string | yes | at most `4096` bytes |
| `folder` | string | yes | at most `4096` bytes |

### Shape `SignInOutcome`

An answer may carry members not listed here; a client ignores them.

Members of SignInOutcome

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `credential_set` | [`CredentialSetResponse`](#shape-credentialsetresponse) | no | |
| `pending` | [`Pending`](#shape-pending) | no | |
| `signed_in` | [`SignedInResponse`](#shape-signedinresponse) | no | |

### Shape `SignedInResponse`

An answer may carry members not listed here; a client ignores them.

Members of SignedInResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `session_id` | string | yes | |
| `user` | [`AccountView`](#shape-accountview) | yes | |

### Shape `SoundNote`

An answer may carry members not listed here; a client ignores them.

Members of SoundNote

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `duration` | integer | yes | `0` to `255` |
| `note` | integer | yes | `0` to `25` |
| `volume` | integer | yes | `0` to `7` |

### Shape `State`

An answer may carry members not listed here; a client ignores them.

Members of State

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `change` | [`BackupChange`](#shape-backupchange) | no | |
| `conditions` | array of [`BackupCondition`](#shape-backupcondition) or null | yes | |
| `counts` | map of string to integer or null | yes | |
| `last_failed` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `last_good` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `restart_note` | string | no | |
| `running` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `time_zone` | string | no | |

### Shape `StateResponse`

An answer may carry members not listed here; a client ignores them.

Members of StateResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `https_origin` | string | no | |
| `https_required` | array of string or null | yes | |
| `login_task` | boolean | yes | |
| `oidc_provider` | string | no | |
| `oidc_unreachable` | string | no | |
| `owner_passwords_only` | boolean | yes | |
| `passkey_login` | boolean | yes | |
| `passkeys` | boolean | yes | |
| `password_length` | [`PasswordLengthView`](#shape-passwordlengthview) | yes | |
| `password_link` | boolean | yes | |
| `registration` | string | yes | |
| `restored` | boolean | yes | |
| `secure` | boolean | yes | |
| `setup_required` | boolean | yes | |
| `setup_token_required` | boolean | yes | |
| `single_user` | boolean | yes | |
| `sso` | string | yes | at most `32` bytes |
| `totp` | boolean | yes | |

### Shape `Status`

An answer may carry members not listed here; a client ignores them.

Members of Status

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `conditions` | array of [`Condition`](#shape-condition) or null | yes | |
| `started_at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `time_zone` | string | yes | |
| `unknown` | array of [`ConditionCode`](#shape-conditioncode) or null | yes | |
| `version` | string | yes | |

### Shape `Stay`

An answer may carry members not listed here; a client ignores them.

Members of Stay

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `other_minutes` | integer | yes | `1` to `52560000` |
| `trusted_days` | integer | yes | `1` to `36500` |

### Shape `StayInput`

A member not listed here is refused.

Members of StayInput

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `other_minutes` | integer | yes | `1` to `52560000` |
| `trusted_days` | integer | yes | `1` to `36500` |

### Shape `StepUpCodeRequest`

A member not listed here is refused.

Members of StepUpCodeRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `code` | string | yes | |

### Shape `TOTPBeginResponse`

An answer may carry members not listed here; a client ignores them.

Members of TOTPBeginResponse

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `text` | string | yes | |
| `ticket` | string | yes | |
| `uri` | string | yes | |

### Shape `TOTPFinishRequest`

A member not listed here is refused.

Members of TOTPFinishRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `code` | string | yes | |
| `current_code` | string | no | |
| `ticket` | string | yes | |

### Shape `TOTPView`

An answer may carry members not listed here; a client ignores them.

Members of TOTPView

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `enrolled` | boolean | yes | |
| `removable` | boolean | yes | |
| `since` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `usable` | boolean | yes | |

### Shape `Tabs`

An answer may carry members not listed here; a client ignores them.

Members of Tabs

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `end_idle_after_ms` | integer | yes | `0` to `31622400000` |
| `kept_in_browser` | boolean | yes | |

### Shape `TabsInput`

A member not listed here is refused.

Members of TabsInput

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `end_idle_after_ms` | integer | yes | `0` to `31622400000` |
| `kept_in_browser` | boolean | yes | |

### Shape `Terminal`

An answer may carry members not listed here; a client ignores them.

Members of Terminal

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `activity` | [`TerminalActivity`](#shape-terminalactivity) | no | |
| `activity_count` | integer | yes | `0` to `9007199254740991` |
| `alias` | string | yes | |
| `created_at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `end_reason` | [`TerminalEndReason`](#shape-terminalendreason) | no | |
| `id` | string | yes | exactly `16` bytes |
| `name` | string | yes | at most `512` bytes |
| `program` | string | yes | at most `20` bytes |
| `progress` | integer | no | `0` to `100` |
| `reports_activity` | boolean | yes | |
| `seen_seq` | integer | yes | `0` to `9007199254740991` |
| `status` | [`TerminalStatus`](#shape-terminalstatus) | yes | |
| `status_seq` | integer | yes | `0` to `9007199254740991` |
| `title` | string | yes | at most `512` bytes |

### Shape `TerminalActivity`

Type\: one of `"working"`, `"waiting"`, `"input"`

### Shape `TerminalEndReason`

Type\: one of `"start_failed"`, `"input_overflow"`

### Shape `TerminalHint`

A member not listed here is refused.

Members of TerminalHint

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `title` | string | yes | at most `2048` bytes |

### Shape `TerminalList`

An answer may carry members not listed here; a client ignores them.

Members of TerminalList

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `kept_in_browser` | boolean | yes | |
| `limit` | integer | yes | `0` to `9007199254740991` |
| `not_ready` | string | yes | |
| `not_ready_reason` | [`NotReadyReason`](#shape-notreadyreason) | no | |
| `restoring` | boolean | yes | |
| `terminals` | array of [`Terminal`](#shape-terminal) or null | yes | |

### Shape `TerminalMessage`

An answer may carry members not listed here; a client ignores them.

Members of TerminalMessage

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |
| `id` | string | yes | exactly `16` bytes |
| `notes` | array of [`SoundNote`](#shape-soundnote) | no | |
| `number` | integer | yes | `0` to `9007199254740991` |
| `status_seq` | integer | yes | `0` to `9007199254740991` |
| `text` | string | no | |

### Shape `TerminalMessages`

An answer may carry members not listed here; a client ignores them.

Members of TerminalMessages

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `last` | integer | yes | `0` to `9007199254740991` |
| `messages` | array of [`TerminalMessage`](#shape-terminalmessage) or null | yes | |
| `run` | string | yes | |

### Shape `TerminalMove`

A member not listed here is refused.

Members of TerminalMove

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `before` | string | no | exactly `16` bytes |

### Shape `TerminalName`

A member not listed here is refused.

Members of TerminalName

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `name` | string | yes | at most `512` bytes |

### Shape `TerminalSeen`

A member not listed here is refused.

Members of TerminalSeen

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `program` | string | yes | at most `20` bytes |
| `status_seq` | integer | yes | `0` to `9007199254740991` |

### Shape `TerminalStatus`

Type\: one of `"idle"`, `"working"`, `"input"`, `"done"`, `"warning"`, `"failed"`, `"exited"`, `"crashed"`, `"ended"`

### Shape `Terminals`

An answer may carry members not listed here; a client ignores them.

Members of Terminals

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `kept_lines` | integer | yes | `0` to `1000000000` |
| `max_open` | integer | yes | `0` to `1000000` |

### Shape `TerminalsInput`

A member not listed here is refused.

Members of TerminalsInput

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `kept_lines` | integer | yes | `0` to `1000000000` |
| `max_open` | integer | yes | `0` to `1000000` |

### Shape `TicketRequest`

A member not listed here is refused.

Members of TicketRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `ticket` | string | yes | |

### Shape `TokenRequest`

A member not listed here is refused.

Members of TokenRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `token` | string | yes | |

### Shape `Trouble`

Type\: one of `"running"`, `"not_kept"`, `"folder_gone"`, `"no_room"`, `"damaged"`, `"refused"`, `"unknown"`, `"failed"`

### Shape `Upstream`

An answer may carry members not listed here; a client ignores them.

Members of Upstream

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `service` | string | yes | |
| `status` | integer | no | `100` to `599` |

### Shape `VersionAnswer`

An answer may carry members not listed here; a client ignores them.

Members of VersionAnswer

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `api` | string | yes | |
| `app` | string | no | |

### Shape `View_Address`

An answer may carry members not listed here; a client ignores them.

Members of View\_Address

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `invalid` | array of [`Fault`](#shape-fault) | no | |
| `offered` | [`Address`](#shape-address) | no | |
| `saved` | [`Saved`](#shape-saved) | no | |
| `secrets` | map of string to [`SecretState`](#shape-secretstate) or null | yes | |
| `tag` | string | yes | |
| `value` | [`Address`](#shape-address) | yes | |

### Shape `View_Factors`

An answer may carry members not listed here; a client ignores them.

Members of View\_Factors

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `invalid` | array of [`Fault`](#shape-fault) | no | |
| `offered` | [`Factors`](#shape-factors) | no | |
| `saved` | [`Saved`](#shape-saved) | no | |
| `secrets` | map of string to [`SecretState`](#shape-secretstate) or null | yes | |
| `tag` | string | yes | |
| `value` | [`Factors`](#shape-factors) | yes | |

### Shape `View_GeneralSettings`

An answer may carry members not listed here; a client ignores them.

Members of View\_GeneralSettings

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `invalid` | array of [`Fault`](#shape-fault) | no | |
| `offered` | [`GeneralSettings`](#shape-generalsettings) | no | |
| `saved` | [`Saved`](#shape-saved) | no | |
| `secrets` | map of string to [`SecretState`](#shape-secretstate) or null | yes | |
| `tag` | string | yes | |
| `value` | [`GeneralSettings`](#shape-generalsettings) | yes | |

### Shape `View_Log`

An answer may carry members not listed here; a client ignores them.

Members of View\_Log

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `invalid` | array of [`Fault`](#shape-fault) | no | |
| `offered` | [`Log`](#shape-log) | no | |
| `saved` | [`Saved`](#shape-saved) | no | |
| `secrets` | map of string to [`SecretState`](#shape-secretstate) or null | yes | |
| `tag` | string | yes | |
| `value` | [`Log`](#shape-log) | yes | |

### Shape `View_Reach`

An answer may carry members not listed here; a client ignores them.

Members of View\_Reach

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `invalid` | array of [`Fault`](#shape-fault) | no | |
| `offered` | [`Reach`](#shape-reach) | no | |
| `saved` | [`Saved`](#shape-saved) | no | |
| `secrets` | map of string to [`SecretState`](#shape-secretstate) or null | yes | |
| `tag` | string | yes | |
| `value` | [`Reach`](#shape-reach) | yes | |

### Shape `View_Settings`

An answer may carry members not listed here; a client ignores them.

Members of View\_Settings

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `invalid` | array of [`Fault`](#shape-fault) | no | |
| `offered` | [`Settings`](#shape-settings) | no | |
| `saved` | [`Saved`](#shape-saved) | no | |
| `secrets` | map of string to [`SecretState`](#shape-secretstate) or null | yes | |
| `tag` | string | yes | |
| `value` | [`Settings`](#shape-settings) | yes | |

### Shape `View_Shell`

An answer may carry members not listed here; a client ignores them.

Members of View\_Shell

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `invalid` | array of [`Fault`](#shape-fault) | no | |
| `offered` | [`Shell`](#shape-shell) | no | |
| `saved` | [`Saved`](#shape-saved) | no | |
| `secrets` | map of string to [`SecretState`](#shape-secretstate) or null | yes | |
| `tag` | string | yes | |
| `value` | [`Shell`](#shape-shell) | yes | |

### Shape `View_Stay`

An answer may carry members not listed here; a client ignores them.

Members of View\_Stay

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `invalid` | array of [`Fault`](#shape-fault) | no | |
| `offered` | [`Stay`](#shape-stay) | no | |
| `saved` | [`Saved`](#shape-saved) | no | |
| `secrets` | map of string to [`SecretState`](#shape-secretstate) or null | yes | |
| `tag` | string | yes | |
| `value` | [`Stay`](#shape-stay) | yes | |

### Shape `View_Tabs`

An answer may carry members not listed here; a client ignores them.

Members of View\_Tabs

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `invalid` | array of [`Fault`](#shape-fault) | no | |
| `offered` | [`Tabs`](#shape-tabs) | no | |
| `saved` | [`Saved`](#shape-saved) | no | |
| `secrets` | map of string to [`SecretState`](#shape-secretstate) or null | yes | |
| `tag` | string | yes | |
| `value` | [`Tabs`](#shape-tabs) | yes | |

### Shape `View_Terminals`

An answer may carry members not listed here; a client ignores them.

Members of View\_Terminals

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `invalid` | array of [`Fault`](#shape-fault) | no | |
| `offered` | [`Terminals`](#shape-terminals) | no | |
| `saved` | [`Saved`](#shape-saved) | no | |
| `secrets` | map of string to [`SecretState`](#shape-secretstate) or null | yes | |
| `tag` | string | yes | |
| `value` | [`Terminals`](#shape-terminals) | yes | |

### Shape `Which`

An answer may carry members not listed here; a client ignores them.

Members of Which

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `code` | string | yes | `1` to `64` bytes |
| `id` | string | yes | at most `1024` bytes |

### Shape `WhichInput`

A member not listed here is refused.

Members of WhichInput

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `code` | string | yes | `1` to `64` bytes |
| `id` | string | yes | at most `1024` bytes |

### Shape `Why`

Type\: one of `"nightly"`, `"by_hand"`, `"by_key"`, `"unknown"`

### Shape `Withdraw`

A member not listed here is refused.

Members of Withdraw

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `asked` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |

### Shape `muteRequest`

A member not listed here is refused.

Members of muteRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `needs` | array of [`Marked`](#shape-marked) | yes | `1` to `500` items |
| `until` | string | no | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |

### Shape `seenRequest`

A member not listed here is refused.

Members of seenRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `at` | string | yes | at most `35` characters; pattern `"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\\.[0-9]{1,9})?(?:Z\|[+-][0-9]{2}:[0-9]{2})$"`; format `"date-time"` |

### Shape `unmuteRequest`

A member not listed here is refused.

Members of unmuteRequest

| Member | Type | Required | Constraints |
| --- | --- | --- | --- |
| `needs` | array of [`WhichInput`](#shape-whichinput) | yes | `1` to `500` items |

Generated by wiregen from the OpenAPI document of version `1.0`.
