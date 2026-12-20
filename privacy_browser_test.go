package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Optional: set JIKE_TEST_CHROME to an installed Chromium executable. Use a
// new browser profile, synthetic storage and random loopback port, never 8787.
func TestPrivacyBrowser(t *testing.T) {
	chrome := os.Getenv("JIKE_TEST_CHROME")
	if chrome == "" {
		t.Skip("set JIKE_TEST_CHROME for browser acceptance")
	}
	a := newPrivacyApp(t)
	a.call("POST", "/api/import", fixtureBackup("before-browser"), nil, 200)
	mux := http.NewServeMux()
	app := a.routes()
	mux.Handle("/", app)
	for _, path := range []string{"/{$}", "/demo/{$}"} {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			rr := httptest.NewRecorder()
			app.ServeHTTP(rr, r)
			for k, v := range rr.Header() {
				w.Header()[k] = v
			}
			if rr.Code != 200 {
				w.WriteHeader(rr.Code)
				_, _ = w.Write(rr.Body.Bytes())
				return
			}
			_, _ = w.Write(bytes.Replace(rr.Body.Bytes(), []byte("</body>"), []byte(`<script src="/browser-acceptance.js"></script></body>`), 1))
		})
	}
	mux.HandleFunc("GET /browser-acceptance.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		fmt.Fprint(w, `(async()=>{
 const el=id=>document.getElementById(id), check=(v,m)=>{if(!v)throw Error(m)};
 const wait=async p=>{for(let i=0;i<200;i++){if(p())return;await new Promise(r=>setTimeout(r,25))}throw Error('UI wait timed out')};
 try{
  await wait(()=>!el('archiveView').hidden);
  const tabs=document.querySelector('.archive-tabs'), actions=document.querySelector('.profile-actions');
  const scan=actions.querySelector('[data-rescan]'), share=actions.querySelector('[data-view-jump="share"]');
  check(scan.offsetWidth && share.offsetWidth && scan.offsetTop===share.offsetTop && actions.scrollWidth<=actions.clientWidth,'profile actions');
  check(tabs.children.length===3 && !tabs.querySelector('[data-view-jump],[data-rescan]'),'local tabs only');
  for(const id of ['interestSection','personaSection','archiveSummary']){
   const tab=tabs.querySelector('[data-section-scroll="'+id+'"]');
   tab.click();
   check(!el('archiveView').hidden,'left archive');
   el(id).scrollIntoView({behavior:'instant'});
   window.dispatchEvent(new Event('scroll'));
   check(tab.getAttribute('aria-current')==='location' && tabs.querySelectorAll('[aria-current]').length===1,'active '+id);
   check(el(id).getBoundingClientRect().top>=tabs.getBoundingClientRect().bottom,'obscured '+id);
  }
  if(location.pathname==='/demo/'){
   check(el('demoToggle').textContent==='返回真实','mode label');
   for(const id of ['startLogin','ybLogin','importFile','settingsImport','logoutBtn','deleteBtn']) check(el(id).disabled,id);
   for(const link of document.querySelectorAll('a[href^="api/export"]')){let r=await fetch(link.href);check(r.ok&&(await r.json()).source==='demo','wrong export')}
   check((await fetch('/api/export')).status===403,'unscoped link allowed');
   scan.click();await wait(()=>el('scanPanel').dataset.state==='done');el('scanClose').click();
   document.querySelector('[data-view="annual"]').click();
   await wait(()=>!el('ybBody').hidden && !el('ybLongPreview').disabled);
   el('ybLongPreview').click();
   await wait(()=>!el('ybLongCanvas').hidden);
   const long=el('ybLongCanvas').querySelector('canvas');
   check(long.width===1080 && long.height===10160,'long poster dimensions');
   check(long.getContext('2d').getImageData(50,5700,1,1).data[0]===10,'chapter six should immediately follow chapter five');
   const years=Array.from(el('ybYear').options,o=>o.value);
   check(years.length>1,'missing historical years');
   for(const year of years.slice(1)){
    el('ybYear').value=year;
    await el('ybYear').onchange({target:el('ybYear')});
    const poster=el('ybLongCanvas').querySelector('canvas');
    check(poster && poster.width===1080&&poster.height===10160,'historical year long poster');
    check(!el('ybLongSave').disabled&&poster.getAttribute('aria-label').startsWith(year),'wrong year');
   }
   el('ybLongPreview').click();
   check(el('ybLongCanvas').hidden && !el('ybLongCanvas').children.length,'long preview not released');
  }else{
   const input=el('settingsImport');const pick=()=>{const d=new DataTransfer();d.items.add(new File([JSON.stringify({posts:[{id:'after-browser',createdAt:'2025-04-01'}]})],'synthetic.json',{type:'application/json'}));input.files=d.files;input.dispatchEvent(new Event('change'))};
   const id=async()=> (await (await fetch('/api/export')).json()).posts[0].id;
   pick();await wait(()=>!el('modal').hidden);check(el('modalContent').textContent.includes('当前有 1 条记录'),'missing preview');el('cancelAction').click();check(await id()==='before-browser','cancellation changed archive');
   pick();await wait(()=>!el('modal').hidden);el('confirmAction').click();await wait(()=>el('modal').hidden);check(await id()==='after-browser','confirmed import missing');
   document.querySelector('[data-view="settings"]').click();await wait(()=>!el('previousBackup').hidden);check((await(await fetch(el('previousBackup').href)).json()).posts[0].id==='before-browser','rollback download');
  }
  document.body.dataset.acceptance='pass';
 }catch(e){document.body.dataset.acceptance='failed: '+e.message}
 })();`)
	})
	ts := httptest.NewServer(mux)
	defer ts.Close()
	for _, path := range []string{"/", "/demo/"} {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		size := "1280,800"
		if path == "/demo/" {
			size = "390,844"
		}
		cmd := exec.CommandContext(ctx, chrome, "--headless", "--window-size="+size, "--disable-gpu", "--disable-background-networking", "--disable-component-update", "--disable-sync", "--no-first-run", "--no-default-browser-check", "--user-data-dir="+t.TempDir(), "--virtual-time-budget=8500", "--dump-dom", ts.URL+path)
		b, e := cmd.Output()
		cancel()
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Contains(b, []byte(`data-acceptance="pass"`)) {
			result := "no result"
			if i := bytes.Index(b, []byte(`data-acceptance="`)); i >= 0 {
				result = strings.SplitN(string(b[i+17:]), `"`, 2)[0]
			}
			t.Fatalf("browser %s: %s", path, result)
		}
		t.Log("browser passed:", path)
	}
}
