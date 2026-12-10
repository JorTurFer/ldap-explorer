package e2e

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/JorTurFer/ldap-explorer/internal/slapdtest"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
)

// TestScreenshots regenerates the images used in docs/USAGE.md from the real UI
// running against the test directory, so they never go stale:
//
//	make screenshots
//
// It only runs when LDAP_EXPLORER_SCREENSHOTS names an output directory.
func TestScreenshots(t *testing.T) {
	out := os.Getenv("LDAP_EXPLORER_SCREENSHOTS")
	if out == "" {
		t.Skip("LDAP_EXPLORER_SCREENSHOTS not set")
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	l := slapdtest.Start(t)
	appURL := startApp(t)
	ctx := browser(t)

	shot := func(name string) {
		t.Helper()
		waitJS(t, ctx, "confirmations gone", `document.getElementById('toasts').children.length === 0`)
		png, err := chromedp.Run(ctx, chromedp.CaptureScreenshot())
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(out, name+".png"), png, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	run(t, ctx, chromedp.EmulateViewport(1180, 720), chromedp.Navigate(appURL), chromedp.WaitVisible("#btnConn"))

	// 1. The connection dialog.
	run(t, ctx, chromedp.Click("#btnConn"), chromedp.WaitVisible("#cURL"),
		set("#cName", "Example directory"), set("#cURL", l.URL), set("#cBind", slapdtest.AliceDN),
		set("#cPass", slapdtest.AlicePW))
	shot("connect")
	run(t, ctx, chromedp.Click("#btnDoConn"))
	waitText(t, ctx, "#status", "Connected to")

	// 2. Browsing: tree expanded, an entry selected.
	root := `.node[title="` + slapdtest.BaseDN + `"]`
	run(t, ctx, chromedp.WaitVisible(root), chromedp.Click(root+" .tw"))
	people := `.node[title="ou=people,` + slapdtest.BaseDN + `"]`
	run(t, ctx, chromedp.WaitVisible(people), chromedp.Click(people+" .tw"))
	alice := `.node[title="` + slapdtest.AliceDN + `"]`
	run(t, ctx, chromedp.WaitVisible(alice), chromedp.Click(alice))
	waitText(t, ctx, "#pane-entry .dn", "uid=alice,")
	run(t, ctx, chromedp.Click("#chkOp"))
	waitJS(t, ctx, "dates decoded", `!!document.querySelector('tr[data-attr="createTimestamp"] .decoded')`)
	waitJS(t, ctx, "photo drawn", `(() => { const i = document.querySelector('tr[data-attr="jpegPhoto"] img.photo'); return !!i && i.complete && i.naturalWidth > 0; })()`)
	run(t, ctx, chromedp.Click("#eGroups"))
	waitJS(t, ctx, "groups shown", `document.querySelectorAll('#eGroupsBox a.grp').length === 2`)
	run(t, ctx, chromedp.Click("#bookmarks > summary"))
	run(t, ctx, chromedp.Click("#eStar"))
	waitText(t, ctx, "#bmCount", "1")
	shot("browse")

	// 2b. The operational attributes, in their own section with a line of explanation each.
	run(t, ctx, eval(`document.getElementById('opTitle').scrollIntoView({block: 'start'})`))
	shot("operational")
	run(t, ctx, chromedp.Click("#chkOp")) // back to the ordinary view for what follows

	// 2c. Following a link from entry to entry, and Back / Forward.
	admins := "cn=admins,ou=groups," + slapdtest.BaseDN
	run(t, ctx, set("#treeFilter", admins), chromedp.SendKeys("#treeFilter", "\r"))
	waitText(t, ctx, "#pane-entry .dn", admins)
	run(t, ctx, chromedp.Click(`#pane-entry tr[data-attr="member"] a.dnlink`))
	waitText(t, ctx, "#pane-entry .dn", slapdtest.AliceDN)
	run(t, ctx, chromedp.Click("#navBack"))
	waitText(t, ctx, "#pane-entry .dn", admins)
	waitJS(t, ctx, "Forward enabled", `!document.getElementById('navForward').disabled`)
	shot("entry-links")

	// 2d. The number of values next to attributes that have several.
	bob := slapdtest.BobDN
	run(t, ctx, set("#treeFilter", bob), chromedp.SendKeys("#treeFilter", "\r"))
	waitText(t, ctx, "#pane-entry .dn", "uid=bob,")
	waitJS(t, ctx, "counters shown", `!!document.querySelector('#pane-entry td.k[data-count]')`)
	shot("entry-counts")

	// 2e. A very long list: the first values, the number, and a button for the rest.
	bulkOU := "ou=bulk," + slapdtest.BaseDN
	run(t, ctx, set("#treeFilter", bulkOU), chromedp.SendKeys("#treeFilter", "\r"))
	waitText(t, ctx, "#pane-entry .dn", "ou=bulk")
	waitJS(t, ctx, "Show all offered", `!!document.querySelector('#pane-entry button.show-all')`)
	run(t, ctx, chromedp.Sleep(700*time.Millisecond)) // let the entry settle (it is drawn again once the schema arrives)
	run(t, ctx, eval(`document.querySelector('#pane-entry button.show-all').scrollIntoView({block: 'center', behavior: 'instant'})`))
	shot("entry-long-list")

	// 3. The query builder: no LDAP knowledge needed.
	run(t, ctx, chromedp.Click(`button[data-tab="search"]`), chromedp.WaitReady("#sBase"),
		set("#sBase", "ou=people,"+slapdtest.BaseDN), set("#sScope", "one"), set("#sAttrs", "uid, cn, mail, telephoneNumber"))
	waitJS(t, ctx, "attribute suggestions", `document.querySelectorAll('#attrList option').length > 50`)
	setAttr(t, ctx, 0, "mail")
	setOp(t, ctx, 0, "endsWith")
	setVal(t, ctx, 0, "@example.org")
	run(t, ctx, chromedp.Click("#builder .bfoot .badd:first-child"))
	setAttr(t, ctx, 1, "createTimestamp")
	setOp(t, ctx, 1, "withinDays")
	setVal(t, ctx, 1, "30")
	waitJS(t, ctx, "preview", `/createTimestamp>=\d{14}Z/.test(document.getElementById('bFilter').textContent)`)
	shot("builder")

	// 4. Its results, as a list.
	run(t, ctx, chromedp.Click("#btnSearch"))
	waitText(t, ctx, "#sOut", "result(s)")
	shot("search-list")

	// 5. The same search as a table, sorted.
	run(t, ctx, chromedp.Click("#viewTable"), chromedp.WaitVisible("#sOut table.rtable"),
		chromedp.Click(`#sOut table.rtable thead th:nth-child(2)`),
		chromedp.Click(`#sOut table.rtable thead th:nth-child(2)`))
	shot("search-table")

	// 5b. Recipes and the explorer.
	run(t, ctx, chromedp.Click(`button[data-tab="recipes"]`), chromedp.WaitVisible("#recipe-find-person"),
		set(`#recipe-find-person [data-param="text"]`, "alice"))
	shot("recipes")
	run(t, ctx, chromedp.Click(`button[data-tab="explore"]`), chromedp.WaitVisible("#xBase"),
		set("#xBase", "ou=people,"+slapdtest.BaseDN), set("#xScope", "one"), chromedp.Click("#btnExplore"))
	waitText(t, ctx, "#xSummary", "Looked at")
	shot("explore")

	// 5b2. Server information and the schema browser.
	run(t, ctx, chromedp.Click(`button[data-tab="server"]`), chromedp.WaitVisible("#srvInfo"))
	waitText(t, ctx, "#srvInfo", "Paged results")
	waitJS(t, ctx, "attributes listed", `document.querySelectorAll('#scList .scitem').length > 50`)
	run(t, ctx, set("#scFilter", "mail"), eval(`document.getElementById('scFilter').dispatchEvent(new Event('input'))`))
	waitJS(t, ctx, "mail first", `document.querySelector('#scList .scitem').dataset.name === 'mail'`)
	run(t, ctx, chromedp.Click(`#scList .scitem[data-name="mail"] a`))
	waitText(t, ctx, "#scDetail", "caseIgnoreIA5SubstringsMatch")
	shot("server")

	// 5b3. Comparing two entries.
	run(t, ctx, chromedp.Click(`button[data-tab="entry"]`), set("#treeFilter", slapdtest.AliceDN), chromedp.SendKeys("#treeFilter", "\r"))
	waitText(t, ctx, "#pane-entry .dn", slapdtest.AliceDN)
	run(t, ctx, chromedp.Click("#ePin"))
	run(t, ctx, set("#treeFilter", "uid=bob,ou=people,"+slapdtest.BaseDN), chromedp.SendKeys("#treeFilter", "\r"))
	waitText(t, ctx, "#eCompare", "Compare with alice")
	run(t, ctx, chromedp.Click("#eCompare"))
	waitJS(t, ctx, "compare dialog", `document.getElementById('compareDlg').open`)
	waitText(t, ctx, "#cmpSummary", "differ")
	shot("compare")
	run(t, ctx, chromedp.Click("#cmpClose"), chromedp.Click("#ePin"))

	// 5b4. The keyboard shortcuts.
	run(t, ctx, chromedp.Click("#btnHelp"))
	waitJS(t, ctx, "help", `document.getElementById('helpDlg').open`)
	shot("shortcuts")
	run(t, ctx, chromedp.Click("#helpClose"))

	// 5c. Passwords: the vault, several users and the Passwords panel.
	run(t, ctx, chromedp.Click("#btnConn"), chromedp.WaitVisible("#cStore"))
	fillConnection(t, ctx, "alice@lab", l.URL, slapdtest.AliceDN, slapdtest.AlicePW, "vault")
	run(t, ctx, chromedp.Click("#btnSaveProfile"))
	waitJS(t, ctx, "create dialog", `document.getElementById('unlockDlg').open`)
	run(t, ctx, set("#uPass", "correct horse battery"), set("#uConfirm", "correct horse battery"))
	shot("vault-create")
	run(t, ctx, chromedp.Click("#uOk"))
	waitText(t, ctx, "#status", "Profile saved")
	run(t, ctx, chromedp.Click("#btnDupProfile"), set("#cName", "bob@lab"), set("#cBind", slapdtest.BobDN), set("#cPass", slapdtest.BobPW),
		chromedp.Click("#btnSaveProfile"))
	waitJS(t, ctx, "bob saved", `document.querySelectorAll('#quickConn option').length === 3`)
	run(t, ctx, chromedp.Click("#btnCancel"), chromedp.Click("#btnVault"), chromedp.WaitVisible("#mList"))
	waitText(t, ctx, `#mList tr[data-profile="bob@lab"] .state`, "saved")
	shot("passwords")
	run(t, ctx, chromedp.Click("#mClose"))

	// 5d. The status bar: a search that takes a while, the second time with an estimate.
	run(t, ctx, chromedp.Click(`button[data-tab="search"]`), chromedp.Click("#modeRaw"),
		set("#sBase", "ou=people,"+slapdtest.BaseDN), set("#sScope", "one"), set("#sFilter", "(objectClass=inetOrgPerson)"))
	slowSearches(t, ctx, 2600)
	run(t, ctx, chromedp.Click("#btnSearch"))
	waitText(t, ctx, "#sOut", "result(s)")
	slowSearches(t, ctx, 8000)
	run(t, ctx, chromedp.Click("#btnSearch"))
	waitJS(t, ctx, "elapsed and estimate", `document.getElementById('actDetail').textContent.includes('usually about') && parseFloat(document.getElementById('actDetail').textContent) >= 1.5`)
	shot("status-bar")
	run(t, ctx, chromedp.Click("#actToggle"), chromedp.WaitVisible("#actHistory li"))
	shot("requests-list")
	run(t, ctx, chromedp.Click("#actToggle"), chromedp.Click("#actCancel"))
	waitText(t, ctx, "#sOut", "Cancelled")
	run(t, ctx, eval(`window.fetch = window.__realFetch`), chromedp.Click("#btnSearch"))
	waitText(t, ctx, "#sOut", "result(s)")

	// 5e. A big branch loads page by page: a "N loaded, more below" row at the end of the list.
	// (The filter is on so that the row does not load the next page by itself before the picture.)
	bulk := `.node[title="ou=bulk,` + slapdtest.BaseDN + `"]`
	run(t, ctx, chromedp.Click(bulk+" .tw"), chromedp.WaitVisible(".more-row"),
		set("#treeFilter", "ou=bulk"), eval(`document.getElementById('treeFilter').dispatchEvent(new Event('input'))`),
		eval(`document.querySelector('.more-row').scrollIntoView({block: 'end'})`))
	shot("tree-more")
	run(t, ctx, set("#treeFilter", ""), eval(`document.getElementById('treeFilter').dispatchEvent(new Event('input'))`), chromedp.Click(bulk+" .tw"))

	// 5f. A branch so big that the directory times out: what the tree says and offers. (With the
	// option "mark entries without children" on: that is the full listing that can time out.)
	run(t, ctx, chromedp.Click("#chkHints"), eval(`(() => {
		const real = window.fetch.bind(window);
		window.fetch = async (url, init) => {
			if (String(url).startsWith('/api/children') && decodeURIComponent(String(url)).includes('dn=ou=groups,')) {
				return new Response(JSON.stringify({ error: 'LDAP Result Code 201 "Network Error": ldap: connection timed out' }), { status: 400, headers: { 'Content-Type': 'application/json' } });
			}
			return real(url, init);
		};
		return true; })()`), chromedp.Click("#btnRefresh"))
	run(t, ctx, chromedp.WaitVisible(`.node[title="`+slapdtest.BaseDN+`"]`), chromedp.Click(`.node[title="`+slapdtest.BaseDN+`"] .tw`))
	waitJS(t, ctx, "branches", `!!document.querySelector('.node[title="ou=groups,`+slapdtest.BaseDN+`"]')`)
	run(t, ctx, chromedp.Click(`.node[title="ou=groups,`+slapdtest.BaseDN+`"] .tw`), chromedp.WaitVisible(".more-row .more-light"))
	shot("tree-timeout")
	run(t, ctx, eval(`window.fetch = window.__realFetch || window.fetch`), chromedp.Click("#chkHints"))

	// 6. Dark theme (follows the system setting), on the table again.
	run(t, ctx, chromedp.Click(`button[data-tab="search"]`))
	if _, err := chromedp.Call(ctx, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{
		Features: []*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: "dark"}}}); err != nil {
		t.Fatal(err)
	}
	shot("search-table-dark")
}
