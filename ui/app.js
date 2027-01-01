'use strict';
const $=s=>document.querySelector(s),esc=x=>String(x??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const icon=n=>'<svg class="ic" aria-hidden="true"><use href="#i-'+n+'"/></svg>';
const sections={Mods:'boxes',Activity:'activity',Backups:'history',Tools:'wrench',Settings:'settings'};
const load=(k,f)=>{try{return localStorage.getItem('kl.'+k)||f}catch{return f}};
const save=(k,v)=>{try{localStorage.setItem('kl.'+k,v)}catch{}};
let api, busy=false, page='Mods', view=load('view','list')==='grid'?'grid':'list', filter='All', sort=load('sort','Name'), loader='All loaders', query='',selected='', toastTimer, historyItems=[];
let s={Games:[],Mods:[],Selected:-1,Version:'0.9.4'};
const game=()=>s.Games[s.Selected],bep=m=>m.Mode==='bepinex-v5',kind=m=>bep(m)?'BepInEx 5':m.Mode==='external-unity-plugin'?'Legacy':'KeeperLoader';
const imageKey=m=>JSON.stringify([m.ID,m.Mode]);
function art(m,mini=false){
 const ok=/^data:image\/png;base64,[a-zA-Z0-9+/=]+$/.test(m.Thumbnail);
 return '<div class="art '+(mini?'mini':'')+'" data-cover="'+esc(imageKey(m))+'" title="'+(ok?'Local thumbnail':'No thumbnail')+'">'+(ok?'<img alt="" src="'+m.Thumbnail+'">':mini?'–':'<small>No thumbnail</small>')+'</div>';
}
const btn=(a,t,i='',cls='',id='',disabled=false,title='')=>'<button type="button" class="'+cls+'" data-act="'+a+'" data-id="'+esc(id)+'" '+(disabled?'disabled ':'')+'title="'+esc(title||t)+'" aria-label="'+esc(title||t)+'">'+(i?icon(i):'')+esc(t)+'</button>';
const opt=(values,chosen)=>values.map(v=>'<option '+(chosen===v?'selected':'')+'>'+esc(v)+'</option>').join('');
const label=m=>bep(m)&&!s.Compat?'BepInEx 5 · off':kind(m);
const tag=m=>'<span class="tag '+(bep(m)?'bep':'')+'">'+label(m)+'</span>';
const toggle=m=>'<button type="button" class="switch" role="switch" data-act="'+(m.Enabled?'disable':'enable')+'" data-id="'+esc(m.ID)+'" aria-label="'+esc(m.Name)+'" aria-checked="'+!!m.Enabled+'" title="'+(m.Enabled?'Disable':'Enable')+' '+esc(m.Name)+'" '+(s.Running||m.Mode==='external-unity-plugin'?'disabled':'')+'></button>';
function notify(msg,error=false,wait=false){
 clearTimeout(toastTimer);const el=$('#toast');el.textContent=msg;el.hidden=!msg;el.className=error?'error':'';
 if(!wait)toastTimer=setTimeout(()=>el.hidden=true,error?9000:3700)
}
function log(msg,error=false){
 historyItems.unshift({time:new Date().toLocaleTimeString(),msg,error});historyItems.length=Math.min(150,historyItems.length)
}
function heading(t,subtitle){return '<div><h2>'+esc(t)+'</h2><p class="sub">'+esc(subtitle)+'</p></div>'}
function empty(iconName,t,sub,action=''){return '<div class="empty">'+icon(iconName)+'<h3>'+esc(t)+'</h3><span>'+esc(sub)+'</span>'+action+'</div>'}
function setting(i,t,sub,actions){return '<div class="line">'+icon(i)+'<div class="description"><strong>'+esc(t)+'</strong><small>'+esc(sub)+'</small></div>'+actions+'</div>'}
function supportLinks(){
 const link=(id,label,art)=>'<button type="button" class="supportLink '+id+'" data-act="support" data-id="'+id+'" title="'+label+' · Opens in your browser" aria-label="'+label+' (opens in browser)"><svg aria-hidden="true" viewBox="0 0 24 24">'+art+'</svg><span class="txt">'+label+'</span></button>';
 const kofi='<path fill="currentColor" stroke="none" d="M1 5h18a5 5 0 0 1 0 10h-2c-.5 3-2.6 5-6 5H7c-4 0-6-2-6-6zm16 3v4h2a2 2 0 0 0 0-4z" fill-rule="evenodd"/><path fill="#f45365" stroke="none" d="M9 16c-1-1-5-3.6-5-6a2.8 2.8 0 0 1 5-1.6A2.8 2.8 0 0 1 14 10c0 2.4-4 5-5 6"/>';
 const coffee='<path d="M5 6h14l1 3H4l1-3Zm2 0V3h10v3M6 9l2 12h8l2-12M7 13h10M8 17h8"/>';
 return '<div class="supportLinks" role="group" aria-label="Optional support">'+link('kofi','Support on Ko-fi',kofi)+link('coffee','Buy Me a Coffee',coffee)+'</div>'
}
function rail(){
 $('#rail').innerHTML='<div class="logo"><img alt="" src="lantern.png"><span class="txt">KeeperLoader</span></div>'+Object.entries(sections).map(([name,i])=>'<button class="navItem '+(page===name?'active':'')+'" data-act="page" data-id="'+name+'" title="'+name+'" aria-label="'+name+'">'+icon(i)+'<span class="txt">'+name+'</span></button>').join('')+supportLinks()+'<div class="foot"><div><span class="dot '+(s.Ready?'green':'amber')+'"></span><span class="txt">'+(s.Ready?(s.Proxy&&s.Proxy!==s.Architecture?'Check startup':'Loader installed'):'Setup needed')+'</span></div><small>v'+esc(s.Version)+' Preview</small></div>';
 $('#hero').innerHTML='<div><h1>Graveyard Keeper</h1><div class="meta">'+(game()?(s.Steam?'Steam':'Local')+' &nbsp;·&nbsp; Unity Mono '+esc(s.Architecture)+' &nbsp;·&nbsp; '+(s.Compat?'BepInEx 5 enabled':s.Ready?'Native mode':'Setup needed'):'Choose your game installation')+'</div></div>'+(game()?btn('launch',s.Running?'Game running':'Launch Game','play','gold','',!s.Steam||s.Running,!s.Steam?'Scan Steam to enable launch':'Launch through Steam'):btn('browse','Locate game','folder-open','gold'));
}
function library(){
 if(!game())return empty('gamepad-2','Find Graveyard Keeper','Scan your Steam libraries or choose the folder containing Graveyard Keeper.exe.',btn('scan','Scan Steam','refresh-cw'));
 if(!s.Ready)return empty('package-open','Install KeeperLoader',game(),btn('loader','Install KeeperLoader','download','gold','',s.Running||!['x86','x64'].includes(s.Architecture)));
 const en=s.Mods.filter(m=>m.Enabled).length;
 return '<div class="head"><h2>Installed mods</h2><span class="count">'+s.Mods.length+'</span>'+btn('refresh','','refresh-cw','flat','',false,'Refresh mods and game status')+'<label class="field">'+icon('search')+'<input autocomplete="off" type="search" aria-label="Search mods" id="search" placeholder="Search mods…" value="'+esc(query)+'"></label>'+btn('install','Install Mod','plus','gold','',s.Running)+'</div><div class="toolbar"><div class="chips">'+['All','Enabled','Disabled'].map((t,i)=>btn('filter',t+'  '+[s.Mods.length,en,s.Mods.length-en][i],'',filter===t?'active':'',t)).join('')+'</div><select aria-label="Loader" class="push" id="loader">'+opt(['All loaders','KeeperLoader','BepInEx 5'],loader)+'</select><select id="sort" aria-label="Sort mods">'+opt(['Name','Name Z–A','Enabled first','Loader','Version'],sort)+'</select><div class="viewset">'+btn('view','','list',view==='list'?'active':'','list',false,'List view')+btn('view','','layout-grid',view==='grid'?'active':'','grid',false,'Grid view')+'</div></div><div id="results" class="layout"></div><div class="hint">'+icon('upload')+'Drop one ZIP, RAR or DLL here to install.<span class="push" id="shown"></span></div>'
}
function details(m){
 const id=m.ID;
 const hint=bep(m)&&!s.Compat?'<div class="banner">BepInEx is inactive. Enable it in Settings to load this plugin.</div>':'';
 return '<aside class="inspector"><div class="line"><small>Mod details</small>'+btn('close','','x','flat push','',false,'Close details')+'</div>'+art(m)+'<div class="info"><h3>'+esc(m.Name)+'</h3><div class="meta">'+tag(m)+' v'+esc(m.Version)+'</div>'+hint+'<div class="line">'+toggle(m)+(m.Enabled?'Enabled':'Disabled')+'</div><p class="sub">'+esc(m.Nexus==='201'?'Load a save to see the map at the bottom right.':m.Nexus?'Nexus Mods #'+m.Nexus:'')+'</p><small>'+esc(m.ID)+'</small><hr>'+btn('update','Update from file','download','',id,s.Running)+btn('restore','Restore previous','history','',id,!m.Previous||s.Running)+btn('folder','Open folder','folder-open','',id)+
 '<details><summary>Thumbnail</summary><p class="sub">Choose a local PNG, JPEG or WebP up to 4 MB.</p>'+btn('thumbnail',m.Thumbnail?'Change image':'Choose image','folder-open','',id)+(m.Thumbnail?btn('clear','Clear thumbnail','trash-2','',id):'')+'</details>'+btn('remove','Uninstall','trash-2','danger',id,s.Running)+'</div></aside>'

}
function results(keep=false){
 const out=$('#results');if(!out)return;
 const pos=keep?($('.scroll')?.scrollTop||0):0;
 const mods=s.Mods.filter(m=>(filter==='All'||m.Enabled===(filter==='Enabled'))&&(loader==='All loaders'||loader===kind(m))&&[m.ID,m.Name,m.Version,kind(m)].join(' ').toLowerCase().includes(query.trim().toLowerCase()));
 mods.sort((a,b)=>{const n=a.Name.localeCompare(b.Name,undefined,{numeric:true});return (sort==='Name Z–A'?-n:sort==='Loader'?kind(a).localeCompare(kind(b)):sort==='Enabled first'?Number(b.Enabled)-Number(a.Enabled):sort==='Version'?b.Version.localeCompare(a.Version,undefined,{numeric:true}):0)||n});
 const m=mods.find(x=>x.ID===selected);
 if(!m)selected='';
 out.classList.toggle('open',!!m);
 $('#shown').textContent=mods.length+' of '+s.Mods.length+' mods';
 if(!mods.length){out.innerHTML='<div class="scroll panel">'+(s.Mods.length?empty('search','No matching mods','Try another search or clear the filters.',btn('reset','Clear filters')):empty('boxes','Your mod library is empty','Choose Install Mod or drop a file to begin.'))+'</div>';return}
 const list=view==='list';
 const head='<div class="row labels"><span>Mod name</span><span>Loader</span><span>Version</span><span>Enabled</span><span></span></div>';
 out.innerHTML='<div class="scroll '+(list?'table':'grid')+'">'+(list?head:'')+mods.map(x=>{
  const name='<div class="trunc" title="'+esc(x.Name)+'">'+esc(x.Name)+'</div>';
  return '<div tabindex="0" role="group" aria-label="'+esc(x.Name)+' details" class="'+(list?'row':'card')+(selected===x.ID?' selected':'')+'" data-act="details" data-id="'+esc(x.ID)+'">'+(list?'<div class="line">'+art(x,true)+name+'</div><span>'+tag(x)+'</span><span class="version">'+esc(x.Version)+'</span>'+toggle(x)+btn('details','','ellipsis','flat',x.ID,false,'Details for '+x.Name):art(x)+'<div class="line"><div class="trunc"><strong>'+name+'</strong><span class="meta">v'+esc(x.Version)+' &nbsp;·&nbsp; '+label(x)+'</span></div>'+toggle(x)+'</div>')+'</div>'
 }).join('')+'</div>'+(m?details(m):'');
 $('.scroll').scrollTop=pos
}
function subpage(){
 const ready=s.Ready,locked=!ready||s.Running;
 if(page==='Activity')return heading('Activity','Actions and errors from this session.')+'<div class="line">'+btn('logs','Runtime logs','folder-open','','',!ready)+btn('bepFolder','BepInEx folder','folder-open','','',!s.Owned)+'</div>'+(ready?'<div class="panel">'+setting('activity','Startup diagnostics','Game '+s.Architecture+' · winhttp.dll '+s.Proxy+' · latest.log — '+s.LogTime+' · BepInEx LogOutput.log — '+s.BepLogTime,btn('refresh','Refresh'))+'</div>':'')+'<div class="panel activity">'+historyItems.map(l=>'<div class="line"><time>'+l.time+'</time><span class="'+(l.error?'red':'')+'">'+esc(l.msg)+'</span></div>').join('')+'</div>';
 if(page==='Backups'){
  const mods=s.Mods.filter(m=>m.Previous);
  return heading('Backups','The most recent restorable version of each installed mod.')+'<div class="line">'+btn('backup','Open backup folder','folder-open','','',!ready)+'</div><div class="panel">'+(mods.length?mods.map(m=>setting('archive',m.Name,kind(m)+'   •   Installed '+m.Version+'   •   Backup '+m.Previous,btn('restore','Restore '+m.Previous,'rotate-ccw','',m.ID,locked))).join(''):empty('history','No previous versions','Updating a mod creates a backup here.'))+'</div>'
 }
 if(page==='Tools')return heading('Tools','Game folders and native package creation.')+'<div class="panel">'+setting('folder','Game files',game()||'Choose a game in Settings.',btn('game','Open folder','','','',!game()))+setting('boxes','Native mods','KeeperLoader packages',btn('mods','Open mods','','','',!ready))+setting('archive','Game saves','Open the save location in Explorer.',btn('saves','Open saves','','','',!game()))+'</div><div class="panel">'+setting('hammer','Build Mod ZIP','Enter the package details, then choose your compiled source folder and a new ZIP destination.','')+'<div class="line"><input id="buildID" placeholder="Mod ID" aria-label="Mod ID"><input id="buildName" placeholder="Display name" aria-label="Display name"><input id="buildVersion" value="1.0.0" aria-label="Version" title="Package version"><input id="minimum" value="0.8.0" title="Minimum loader version" aria-label="Minimum loader version">'+btn('build','Choose folder…','folder-open','gold','',!game())+'</div></div>';
 return heading('Settings','Game installation, appearance and runtime controls.')+'<div class="panel">'+setting('hard-drive','Game location',game()||'No installation selected',btn('scan','Scan Steam','refresh-cw')+btn('browse','Browse…','folder-open'))+(s.Games.length>1?'<div class="line"><select id="games" aria-label="Game installation">'+opt(s.Games,game())+'</select></div>':'')+setting('box','KeeperLoader runtime',ready?'Installed '+s.Runtime+(s.Compat?' · Restore native mode before updating the runtime.':''):'Windows x86 / x64 · Unity Mono',btn('loader',ready?'Update runtime':'Install runtime','','','',!game()||s.Compat||s.Running||!['x86','x64'].includes(s.Architecture)))+
 setting('puzzle','BepInEx 5.4.23.5',s.Compat?'Enabled · Use native mode to pause all BepInEx plugins.':'Optional support for trusted Windows x86 / x64 Mono plugins.',btn('compat',s.Compat?'Repair':'Enable BepInEx','','','',locked||!['x86','x64'].includes(s.Architecture))+(s.Compat?btn('native','Native mode','','','',locked):''))+
 setting('shield-check','Safe mode',s.Safe?'Next launch will skip mods once.':'Skip all mods for one launch.',btn('safe',s.Safe?'Cancel safe mode':'Skip mods once','','','',locked))+
 setting('list','Compact rows','Show more mods in list view.',btn('compact',document.body.classList.contains('compact')?'Use standard':'Use compact'))+
 setting('download','Manager v'+s.Version,[s.ManagerPath,s.ManagerStatus].filter(Boolean).join(' · ')||'Select a trusted manager update ZIP.',btn('manager','Update from ZIP','','','',s.Running))+
 setting('history','Release history','See what changed in each version of KeeperLoader.',btn('changelog','Changelog'))+
 setting('square-arrow-out-up-right','Classic interface','Close this window and use the original manager.',btn('classic','Open classic'))+'</div><div class="panel">'+setting('trash-2','Removal','Remove external plugins before removing compatibility.',btn('removeCompat','Remove BepInEx','','danger','',!s.Owned||s.Running)+btn('removeLoader','Remove loader','','danger','',locked||s.Owned))+'</div>'
}
function render(keep=false){
 const y=keep?($('.scroll')?.scrollTop||0):0,top=keep?$('#workspace').scrollTop:0;
 rail();
 $('#workspace').innerHTML=(s.Warning?'<div class="banner">'+esc(s.Warning)+(s.Repairable?btn('repairStartup','Repair startup','wrench','gold','',s.Running):'')+'</div>':'')+(s.Running?'<div class="banner">Close Graveyard Keeper to make changes. '+btn('refresh','Refresh status','refresh-cw','flat')+'</div>':'')+(s.Safe&&page==='Mods'?'<div class="banner">Safe mode will skip mods on the next launch.</div>':'')+(page==='Mods'?library():subpage());
 results();if($('.scroll'))$('.scroll').scrollTop=y;$('#workspace').scrollTop=top
}
const reset=()=>{filter='All';loader='All loaders';query='';selected=''};
async function run(action,id='',arg=''){
 if(busy)return;
 busy=true;document.body.classList.add('working');$('#frame').inert=true;notify(action==='scan'?'Scanning Steam…':action==='thumbnail'?'Choosing image…':'Working…',false,true);
 let err='',msg='';
 try{
  if(action==='thumbnail'){
   const mod=s.Mods.find(x=>x.ID===id);
   if(await api.Thumbnail(id,mod.Mode))msg='Thumbnail saved on this PC.'
  }else if(action!=='refresh'){msg=await api.Action(action,id,arg)}
  if((action==='manager'||action==='classic')&&msg){notify(msg,false,true);return}
 }catch(e){err=e instanceof Error?e.message:String(e)}
 try{
  const fresh=await api.State();
  if(fresh.Games[fresh.Selected]!==game())reset();
  s=fresh;
  if((action==='install'||action==='loader'||action==='browse')&&msg){page='Mods';reset()}
  if(msg||err)log(err||msg,!!err);
  render(true);
 }catch(e){err=String(e)}
 busy=false;document.body.classList.remove('working');$('#frame').inert=false;notify(err||msg,!!err)
}
document.addEventListener('click',ev=>{
 const el=ev.target.closest('[data-act]');if(!el||el.disabled||busy)return;
 const a=el.dataset.act,id=el.dataset.id||'';
 switch(a){
 case 'changelog':openChangelog(false);return;
 case 'support':api.Support(id).catch(e=>notify(String(e),true));return;
 case 'page':page=id;render();return;
 case 'close':selected='';results(true);return;
 case 'details':selected=id===selected?'':id;results(true);return;
 case 'reset':reset();render();return;
 case 'filter':filter=id;render();return;
 case 'view':view=id;save('view',view);render();$('.selected')?.scrollIntoView({block:'nearest'});return;
 case 'compact':document.body.classList.toggle('compact');save('compact',document.body.classList.contains('compact')?'1':'0');render(true);return;
 case 'build':return run(a,$('#buildID').value,[$('#buildName').value,$('#buildVersion').value,$('#minimum').value].join('\n'));
 default:return run(a,id)
 }
});
document.addEventListener('input',e=>{if(e.target.id==='search'){query=e.target.value;results()}});
document.addEventListener('change',e=>{
 const el=e.target;
 if(el.id==='loader'){loader=el.value;results()}
 if(el.id==='sort'){sort=el.value;save('sort',sort);results()}
 if(el.id==='games')run('select','',String(el.selectedIndex))
});
document.addEventListener('keydown',e=>{
 if(busy||releaseDialog.open)return;
 if(e.key==='Escape'){selected='';results(true)}
 if(e.ctrlKey&&e.key.toLowerCase()==='f'&&$('#search')){e.preventDefault();$('#search').focus()}
 if((e.key==='Enter'||e.key===' ')&&e.target.matches('[role=group]')){e.preventDefault();e.target.click()}
});
function dropped(x,y,paths){
 $('#drop').hidden=true;if(busy||releaseDialog.open)return;
 if(!paths||paths.length!==1)return notify('Drop one mod at a time.',true);
 if(!s.Ready||s.Running)return notify('Install the loader and close the game before importing.',true);
 if(!/\.(zip|rar|dll)$/i.test(paths[0]))return notify('Choose a ZIP, RAR or DLL file.',true);
 run('install','',paths[0])
}
let dragTimer;
window.addEventListener('dragover',e=>{e.preventDefault();if(releaseDialog.open)return;clearTimeout(dragTimer);$('#drop').hidden=false;dragTimer=setTimeout(()=>$('#drop').hidden=true,350)});
window.addEventListener('drop',e=>{e.preventDefault();$('#drop').hidden=true});
const releaseDialog=$('#changelog');
for(const button of releaseDialog.querySelectorAll('button')){
 button.addEventListener('click',()=>releaseDialog.close())
}
let releases;
async function openChangelog(onStartup,prior=false){
 try{
  if(onStartup&&!await api.ChangelogOnStart(prior))return;
  releases??=await api.Changelog();
  if(!releases?.length||releases[0].version!==s.Version)throw new Error('Release notes unavailable for this version.');
  if(releaseDialog.open)return;
  $('#releaseTitle').textContent=onStartup?'What’s new in v'+s.Version:'Changelog';
  const list=$('#releaseList');
  list.innerHTML=releases.map(({version,title,changes},i)=>
   (i===1?'<h3>Earlier versions</h3>':'')+
   '<details'+(i===0?' open':'')+'><summary><span class="releaseVersion">v'+esc(version)+'</span><strong>'+esc(title)+'</strong>'+
   (i===0?'<span class="releaseCurrent">Current</span>':'')+icon('chevron-right')+
   '</summary><ul>'+changes.map(text=>'<li>'+esc(text)+'</li>').join('')+'</ul></details>'
  ).join('');
  releaseDialog.showModal();
  list.scrollTop=0
 }catch(e){if(!onStartup)notify(String(e),true);log(String(e),true)}
}
async function start(){
 const previousPrefs=['compact','sort','view','nexusImages'].some(key=>load(key,'')!=='');
 if(load('compact','0')==='1')document.body.classList.add('compact');
 for(let i=0;i<120&&!window.go?.main?.Desktop;i++)await new Promise(r=>setTimeout(r,50));
 api=window.go?.main?.Desktop;
 if(!api){$('#workspace').textContent='Desktop connection failed. Restart KeeperLoader with --classic to use the original interface.';return}
 window.runtime?.OnFileDrop?.(dropped,false);
 await run('scan');
 let updated=false;
 if(api.Ready&&$('#workspace').childElementCount){
  try{
   const status=await api.Ready();
   if(status){updated=true;s.ManagerStatus=status;log(status);notify(status)}
  }catch(e){notify(String(e),true)}
 }
 if($('#workspace').childElementCount)await openChangelog(true,updated||previousPrefs)
}
start();
