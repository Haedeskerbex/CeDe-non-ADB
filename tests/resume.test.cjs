const test = require('node:test');
const assert = require('node:assert/strict');
const {handoff, capturePlayback, timeLabel} = require('../extension/resume.js');
const at = (page,seconds=3651) => handoff(page,{page,seconds});
test('YouTube replaces stale times and keeps playlist data',()=>{
  const result=at('https://www.youtube.com/watch?v=abc&t=3&start=100&list=X&index=2#t=4');
  assert.equal(result.url,'https://www.youtube.com/watch?v=abc&t=3651s&list=X&index=2');
  assert.match(result.note,/1:00:51/);
  assert.equal(at('https://youtu.be/abc',0).url,'https://youtu.be/abc?t=0s');
  assert.equal(at('https://youtube.com/shorts/abc',31).url,'https://youtube.com/watch?v=abc&t=31s');
});
test('Netflix only requests time for an actual watch URL',()=>{
  const result=at('https://www.netflix.com/watch/123?trackId=5',61);
  assert.equal(result.url,'https://www.netflix.com/watch/123?trackId=5&t=61');
  assert.equal(result.badge,'Try');
  assert.equal(at('https://netflix.com/browse').url,'https://netflix.com/browse');
});
test('Atlantic preserves the episode and offers a manual time',()=>{
  const url='https://atlantic.bz/series?id=10#episode-2';
  const r=at(url,75);
  assert.equal(r.url,url);
  assert.match(r.note,/01:15/);
  assert.equal(at(url,null).url,url);
});
test('cross-site frames, navigation, invalid times and unrelated links stay unchanged',()=>{
  const url='https://youtube.com/watch?v=abc';
  for(const value of [null,NaN,Infinity,-1,4.5]) assert.equal(at(url,value).url,url);
  assert.equal(handoff(url,{page:url+'1',seconds:10}).url,url);
  for(const raw of ['https://notyoutube.com/watch?v=x','https://youtube.com.evil.example/watch?v=x','https://example.org/#section'])assert.equal(at(raw).url,raw);
});
test('native video and Vimeo timestamps',()=>{
  assert.equal(at('https://example.org/a.mp4?x=1#t=90',31).url,'https://example.org/a.mp4?x=1#t=31');
  assert.equal(at('https://vimeo.com/123',93).url,'https://vimeo.com/123#t=1m33s');
  assert.equal(timeLabel(3599),'59:59');
});
function player(overrides={}) {
  return {readyState:4,duration:4500,currentTime:312.9,closest:()=>null,
    getBoundingClientRect:()=>({top:0,left:0,right:640,bottom:360,width:640,height:360}),...overrides};
}
function doc(players=[],frames=[],advert=false) {
  return {defaultView:{innerWidth:1200,innerHeight:800,getComputedStyle:el=>el.style||{}},
    querySelector:()=>advert,querySelectorAll:s=>s==='iframe'?frames:players};
}
test('select playing player, skip hidden previews, ads and live streams',()=>{
  global.location={href:'https://youtube.com/watch?v=test'};
  global.document=doc([player({currentTime:25,paused:true}),player({currentTime:78,style:{display:'none'}}),player()]);
  assert.equal(capturePlayback().seconds,312);
  global.document=doc([player()],[],true);
  assert.equal(capturePlayback().seconds,null);
  global.document=doc([player({duration:Infinity}),player({ended:true})]);
  assert.equal(capturePlayback().seconds,null);
  global.document=doc([], [player({contentDocument:null}),player({contentDocument:doc([player({paused:true})])})]);
  assert.equal(capturePlayback().seconds,312);
});

test('toolbar timestamps playback, context links and plain mode skip inspection',async()=>{
  const vm=require('node:vm'),fs=require('node:fs');
  const page='https://youtube.com/watch?v=test';
  let click,context,inspections=0;
  const sent=[], direct=[];
  const chrome={
    runtime:{onInstalled:{addListener(){}},sendNativeMessage:async(_,m)=>{sent.push(m.url);direct.push(m.direct);return {sent:true}}},
    storage:{local:{get:async()=>({target:{model:'TV'}})}},
    action:{onClicked:{addListener:f=>click=f},setTitle(){},setBadgeText(){},setBadgeBackgroundColor(){}},
    contextMenus:{onClicked:{addListener:f=>context=f}},
    scripting:{executeScript:async({args})=>{
      if(args)return [];
      inspections++;
      return [{result:{page,seconds:75}}];
    }}
  };
  const env=vm.createContext({chrome,URL,importScripts(){}});
  for(const f of ['resume','worker'])vm.runInContext(fs.readFileSync('extension/'+f+'.js','utf8'),env);
  const tab={url:page,id:1};
  await click(tab);
  context({pageUrl:page,linkUrl:'https://example.org/',menuItemId:'send'},tab);
  context({pageUrl:page,menuItemId:'plain'},tab);
  await new Promise(resolve=>setImmediate(resolve));
  assert.deepEqual(sent,[page+'&t=75s','https://example.org/',page]);
  assert.equal(inspections,1);
  assert.deepEqual(direct,[false,false,true]);
});
