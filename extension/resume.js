// Runs in an isolated world only when the user sends the current page.
// Read player state, never media source URLs, cookies, or page storage.
function capturePlayback() {
  const candidates = [];
  function visit(doc) {
    if (doc.querySelector('.html5-video-player.ad-showing, .html5-video-player.ytp-live')) return;
    const win = doc.defaultView;
    function visible(el) {
      const box = el.getBoundingClientRect();
      const style = win.getComputedStyle(el);
      return box.width > 0 && box.height > 0 && style.display !== 'none' &&
        style.visibility !== 'hidden' && style.opacity !== '0';
    }
    for (const video of doc.querySelectorAll('video')) {
      if (video.ended || video.readyState < 1 || !Number.isFinite(video.duration) ||
          video.duration <= 0 || !Number.isFinite(video.currentTime) ||
          video.currentTime < 0 || video.currentTime >= video.duration ||
          !visible(video) || video.closest('.ad-showing')) continue;
      const rect = video.getBoundingClientRect();
      const area = Math.max(0, Math.min(rect.right, win.innerWidth) - Math.max(rect.left, 0)) *
        Math.max(0, Math.min(rect.bottom, win.innerHeight) - Math.max(rect.top, 0));
      const pip = doc.pictureInPictureElement === video;
      if (!area && !pip && video.paused) continue;
      candidates.push({seconds: Math.floor(video.currentTime), area,
        rank: pip ? 4 : !video.paused && !video.muted ? 3 : !video.paused ? 2 : 1});
    }
    for (const frame of doc.querySelectorAll('iframe')) {
      try {
        if (visible(frame) && frame.contentDocument) visit(frame.contentDocument);
      } catch { /* A cross-origin player is outside activeTab access. */ }
    }
  }
  visit(document);
  candidates.sort((a, b) => b.rank - a.rank || b.area - a.area);
  return {page: location.href, seconds: candidates[0]?.seconds ?? null};
}

function timeLabel(seconds) {
  const pad = n => String(n).padStart(2, '0');
  const h = Math.floor(seconds / 3600);
  return (h ? h + ':' : '') + pad(Math.floor(seconds / 60) % 60) + ':' + pad(seconds % 60);
}

function handoff(raw, sample) {
  const plain = {url: raw, note: '', badge: 'OK'};
  if (!sample || sample.page !== raw) return plain;
  const u = new URL(raw);
  const host = u.hostname;
  const domain = name => host === name || host.endsWith('.' + name);
  const youtube = domain('youtube.com') || host === 'youtu.be';
  const netflix = domain('netflix.com') && /^\/watch\/\d+\/?$/.test(u.pathname);
  const atlantic = domain('atlantic.bz');
  const s = sample.seconds;
  if (!Number.isSafeInteger(s) || s < 0) {
    if (youtube || netflix || atlantic) plain.note = 'Page only. No readable on-demand video.';
    return plain;
  }

  const time = timeLabel(s);
  const manual = {url: raw, note: 'Page only. Seek to ' + time + ' on the TV.', badge: 'Page'};
  if (youtube) {
    const short = u.pathname.match(/^\/(?:shorts|embed)\/([\w-]+)\/?$/);
    if (short) {
      u.pathname = '/watch';
      u.searchParams.set('v', short[1]);
    } else if (!(host === 'youtu.be' && u.pathname.length > 1) &&
               !(u.pathname === '/watch' && u.searchParams.get('v'))) return manual;
    u.searchParams.delete('start');
    u.searchParams.delete('time_continue');
    u.searchParams.set('t', s + 's');
    if (/^#t=/.test(u.hash)) u.hash = '';
  } else if (netflix) {
    u.searchParams.set('t', String(s));
    return {url: u.href, badge: 'Try', note: 'Requested ' + time + '. Netflix may use its own progress.'};
  } else if (/\.(mp4|webm|ogv|m4v)$/i.test(u.pathname) && (!u.hash || /^#t=/.test(u.hash))) {
    u.hash = 't=' + s;
  } else if (domain('vimeo.com') && /^\/(video\/)?\d+\/?$/.test(u.pathname) &&
             (!u.hash || /^#t=/.test(u.hash))) {
    u.hash = 't=' + Math.floor(s / 60) + 'm' + s % 60 + 's';
  } else {
    return manual;
  }
  return {url: u.href, badge: 'Time', note: 'Requested playback at ' + time + '.'};
}

if (typeof module !== 'undefined') module.exports = {handoff, capturePlayback, timeLabel};
