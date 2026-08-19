# Clarizen/AdaptiveWork — Reverse Engineering Notes (clean-room)

Target: https://app2.clarizen.com (AdaptiveWork PPM)
User: Bayu Indrawan (userId 14031, org "PT. SOLTIUS INDONESIA", orgId 40747521, clzUserId 896228289)
App version: 26_08_0_1

## Arsitektur (HYBRID)
1. **Main app** = ASP.NET WebForms (`/Clarizen/*.aspx`) — login, menu, Timesheet page, Ajax.
2. **MyWork dashboard** = React SPA terpisah di iframe `servicesapp2.clarizen.com/tmbr/` — pakai JWT sessionId di URL.
3. **Timesheet** = halaman ASP.NET (`/Clarizen/TeamSpace/Timesheet`) + data via XHR POST `/Clarizen/Ajax` + `BCSMetadata.aspx` + `BCSUserSettings.aspx`.

## Auth
- Login POST ke `/Clarizen/Pages/Service/Login.aspx` (WebForms: __VIEWSTATE + txtLogin + txtPassword + lbtLogin). CAPTCHA ada tapi TIDAK wajib.
- Sukses → redirect `/Clarizen/MyWork`. Cookies: CZAUTHSV, BCSSingleOn, ASP.NET_SessionIdSV, userState (semua HttpOnly).
- React app auth: `Authorization: Session <JWT>` di tiap request `/tmbr/api/*`. JWT payload: name, email, userId, orgId, clzUserId, apiBaseURL=https://api2.clarizen.com/v2.0, exp ~4 jam.

## Menu utama
New, Custom Actions, Recent Items, Favorites, Social, My Work, Timesheets, Resource Load, Show Me, My Details, Help, Log Out

## MyWork dashboard (React SPA /tmbr/api/)
- pageview/GetUserData
- pageview/GetFeatureFlag?flagKey=enableTimesheets|useNewTasksGrid
- admin/gettemplate
- timesheets/TimesheetsWidget (POST)
- widget/TasksWidget/RemainingTasksCount → "0"
- widget/TasksWidget/TasksOnYourPlateCount → "3"
- widget/UtilizationWidget (POST)
- Tasks, Tasks/AvailableColumns (POST)

Data yang dirender (dashboard, user Bayu):
- Overdue Tasks: 0 | Tasks Due This Week: 3 | Planned Tasks: 10 | Tasks at Risk: 0
- My Timesheets: 0 h out of 32 h (17/08/26 - 23/08/26)
- Weekly Workload: 600%

## Timesheet page (/Clarizen/TeamSpace/Timesheet)
Grid 7 hari (Mon-Sun: 17-23/08/26), kolom: PROJECT | PROJECT CUSTOMERS | NAME | DUE DATE | MIN/MAX REPORTED DATE | Mon..Sun (jam) | TOTAL
Mode: Simple View, 10 Work Items, submit button, filters.

Work items user Bayu (10):
1. SME - AMC: License, Jan 2026 - Dec 2026 Intecs Teknikatama Industri SO 2686004933 → AMC - Activity
2. SME - AMC & AMS PRESALES SME 2026 → Assesment SAH - Integrasi with Bank BNI
3. SME - AMC & AMS PRESALES SME 2026 → Assessment Reimbursement PT. Dermanesia
4. Non Project Work → Bench Time
5. Development Product - AI Report Analysis 2026 → Development
6. [SME] SBO Integration with Bank BCA KHONG GUAN BISCUIT FACTORY SO 2668000487 → Final Preparation
7. ENTERPRISE -PRESALES-2026 → Presales Catur Langgeng Abadi (CLA)
8. [SME] SBO Integration with Bank BCA Serena Indopangan SO 2668000488 → Realization & Develop Bank Integ

## Data API utama (backend /Clarizen/Ajax + BCSMetadata)
- BCSMetadata.aspx → metadata skema (entitas/fields)
- BCSUserSettings.aspx → user settings
- /Clarizen/Ajax (XHR POST) → data timesheet grid + CRUD
- api2.clarizen.com/v2.0 → REST API entity (query 404 di root; butuh path entity bener)

## Skema entity (dari JS bundle + halaman)
User, Project, Task, Milestone, Timesheet, TimesheetEntry, WorkItem, Hours, Workload, ProjectCustomer (klien), SO (Sales Order ref)

## Design tokens
Font: Muli + Work Sans. Warna: perlu screenshot. Layout: ag-grid (tabel), MUI, Redux.
