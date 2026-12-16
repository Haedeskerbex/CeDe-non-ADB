const $ = id => document.getElementById(id);
const host = 'org.cede.remote';
const phases = ['connection', 'pairing', 'details'];
let saved, port, timer;
let busy = false;

function notice(message = '', error = false) {
  $('notice').textContent = message;
  $('notice').classList.toggle('error', error);
}

function show(phase) {
  notice();
  const index = phases.indexOf(phase);
  document.querySelectorAll('li').forEach((item, i) => {
    $(phases[i]).hidden = i !== index;
    if (i === index) item.setAttribute('aria-current', 'step');
    else item.removeAttribute('aria-current');
    item.classList.toggle('done', i < index);
    item.firstElementChild.textContent = i < index ? '✓' : i + 1;
  });
  $(phase).querySelector('h1').focus({preventScroll: true});
  window.scrollTo(0, 0);
}

async function request(message, progress, done, failed = () => {}) {
  if (busy) return;
  busy = true;
  const controls = document.querySelectorAll('button,input');
  controls.forEach(el => el.disabled = true);
  notice(progress);
  try {
    const data = await chrome.runtime.sendNativeMessage(host, message);
    if (data.error) {
      failed();
      notice(data.error, true);
    } else {
      notice();
      done(data);
    }
  } catch {
    failed();
    notice('CeDe Remote helper unavailable. Run the installer for this browser and retry.', true);
  } finally {
    controls.forEach(el => el.disabled = false);
    busy = false;
  }
}

function discover() {
  $('nearby').textContent = 'Looking for devices…';
  request({op: 'discover'}, '', ({devices}) => {
    $('nearby').replaceChildren();
    if (!devices.length) $('nearby').textContent = 'No devices found. Enter your TV address below.';
    for (const tv of devices) {
      const button = document.createElement('button');
      button.className = 'device';
      button.textContent = tv;
      button.onclick = () => {
        $('address').value = tv;
        $('connect').focus();
        notice('Confirm this address matches your TV before connecting.');
      };
      $('nearby').append(button);
    }
  }, () => $('nearby').textContent = 'Discovery unavailable.');
}

function connection(tv = '') {
  $('cancel').hidden = !saved;
  $('address').value = tv;
  $('pairForm').reset();
  show('connection');
  discover();
}

function stop() {
  clearTimeout(timer);
  if (port) port.disconnect();
  port = null;
  $('code').value = '';
  $('pair').disabled = false;
  $('connect').disabled = false;
  $('refresh').disabled = false;
  $('address').disabled = false;
  document.querySelectorAll('.device').forEach(el => el.disabled = false);
}

function retry(message) {
  stop();
  show('connection');
  notice(message, true);
}

$('refresh').onclick = discover;
$('connectForm').onsubmit = event => {
  event.preventDefault();
  if (busy || port) return;
  const tv = $('address').value.trim();
  $('connect').disabled = $('refresh').disabled = true;
  $('address').disabled = true;
  document.querySelectorAll('.device').forEach(el => el.disabled = true);
  notice('Requesting a code on your TV…');
  const session = chrome.runtime.connectNative(host);
  port = session;
  timer = setTimeout(() => retry('Pairing timed out. Request a new code.'), 100000);
  session.onDisconnect.addListener(() => {
    const error = chrome.runtime.lastError;
    if (session === port) retry(error ? 'Check the CeDe Remote helper installation.' : 'Connection closed. Retry pairing.');
  });
  session.onMessage.addListener(async data => {
    if (session !== port) return;
    if (data.error) return retry(data.error);
    if (data.waiting) {
      $('model').textContent = 'Check the screen of the TV at ' + tv + ' for the CeDe Remote code.';
      show('pairing');
      $('code').focus();
      return;
    }
    stop();
    const target = {model: data.model || 'Android TV', tv: data.tv, fingerprint: data.fingerprint};
    try {
      await chrome.storage.local.set({target});
      saved = target;
      details();
      statusText('Connected', true);
    } catch {
      retry('Could not save your TV. Please try again.');
    }
  });
  session.postMessage({op:'pair', tv});
};
$('back').onclick = () => { stop(); show('connection'); };
$('pairForm').onsubmit = event => {
  event.preventDefault();
  if (!port || $('pair').disabled) return;
  $('pair').disabled = true;
  port.postMessage({op:'confirm', code:$('code').value});
  $('code').value = '';
  notice('Verifying the code…');
};

function statusText(text, connected = false) {
  $('state').textContent = text;
  $('state').classList.toggle('online', connected);
}

function details() {
  show('details');
  $('title').textContent = saved.model || 'TV details';
  statusText('Saved TV');
  const fields = [
    ['TV address', saved.tv], ['Connection', 'Android TV Remote'],
    ['Open links with', 'TV default browser or associated app']
  ];
  $('info').replaceChildren();
  for (const [name, value] of fields) {
    if (!value) continue;
    const term = document.createElement('dt');
    const desc = document.createElement('dd');
    term.textContent = name;
    desc.textContent = value;
    $('info').append(term, desc);
  }
}

function check() {
  statusText('Checking connection…');
  request({...saved, op:'check'}, '', () => statusText('Connected', true),
    () => statusText('Connection unverified'));
}

$('check').onclick = check;
$('test').onclick = () => request({...saved, op: 'send', url: 'https://example.org/'}, 'Sending test link…', () => {
  statusText('Connected', true);
  notice('Sent the link. Look for Example Domain on your TV.');
}, () => statusText('Test failed'));
$('switch').onclick = () => connection();
$('cancel').onclick = () => { stop(); details(); check(); };
$('forget').onclick = () => {
  if (!confirm('Delete this computer’s CeDe Remote pairing key? All TVs and browser profiles using this key will need to pair again.')) return;
  request({op:'forget'}, 'Removing pairing…', () => {
    chrome.storage.local.remove('target').then(() => {
      saved = null;
      connection();
    });
  });
};

chrome.storage.local.get('target').then(({target}) => {
  saved = target;
  if (!saved) return connection();
  details();
  check();
});
