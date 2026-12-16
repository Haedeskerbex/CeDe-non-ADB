importScripts('resume.js');
const title = 'CeDe Remote · Send to TV';
chrome.runtime.onInstalled.addListener(({reason}) => {
  chrome.contextMenus.removeAll(() => {
    chrome.contextMenus.create({id:'send', title, contexts:['link','page','video']});
    chrome.contextMenus.create({id:'plain', title:'Send directly to TV (original URL)', contexts:['action']});
    chrome.contextMenus.create({id:'setup', title:'TV settings', contexts:['action']});
  });
  if (reason === 'install') chrome.runtime.openOptionsPage();
});

async function prepare(url, tabId) {
  try {
    const [{result}] = await chrome.scripting.executeScript({
      target: {tabId}, func: capturePlayback
    });
    return handoff(url, result);
  } catch {
    return {url, badge:'Page', note:'Page only. Player unavailable.'};
  }
}

async function send(url, tabId, resume = true, direct = false) {
  const {target} = await chrome.storage.local.get('target');
  if (!target) return chrome.runtime.openOptionsPage();
  async function status(text, color, message) {
    await chrome.action.setBadgeBackgroundColor({tabId,color});
    await chrome.action.setBadgeText({tabId,text});
    await chrome.action.setTitle({tabId,title:message});
  }
  if (!/^https?:\/\//i.test(url || '')) return status('!', '#ae3131', 'Choose an HTTP or HTTPS page');
  const link = resume ? await prepare(url, tabId) : {url, badge:'OK', note:''};
  await status('…','#43526b','Connecting to TV');
  let result;
  try {
    result = await chrome.runtime.sendNativeMessage('org.cede.remote',{...target,op:'send',url:link.url,direct});
  } catch {
    result = {error:'Install the CeDe Remote helper, then retry'};
  }
  if (!result.sent) return status('!', '#ae3131', result.error || 'Could not send link');
  const note = link.note;
  await status(link.badge, ['Page','Try'].includes(link.badge) ? '#905500' : '#08766f',
    ('Sent to ' + target.model + '. ' + note).trim());
  if (note) {
    // Only the local time and delivery mode appear on the laptop.
    await chrome.scripting.executeScript({
      target: {tabId}, args:[url, note],
      func: (page, message) => {
        if (location.href !== page) return;
        const label = document.createElement('div');
        label.setAttribute('role','status');
        label.textContent = 'CeDe · ' + message;
        label.style.cssText = 'all:initial;position:fixed;right:18px;top:18px;z-index:2147483647;max-width:340px;background:#103733;color:white;border-radius:10px;padding:12px 16px;font:15px/1.5 system-ui;box-shadow:0 4px 24px #0004;pointer-events:none';
        (document.fullscreenElement || document.documentElement).append(label);
        setTimeout(() => label.remove(), 6500);
      }
    }).catch(()=>{});
  }
}
chrome.action.onClicked.addListener(tab=>send(tab.url,tab.id));
chrome.contextMenus.onClicked.addListener((info,tab)=>{
  if (info.menuItemId === 'setup') chrome.runtime.openOptionsPage();
  else send(info.linkUrl || info.pageUrl,tab.id,!info.linkUrl && info.menuItemId !== 'plain', info.menuItemId === 'plain');
});
