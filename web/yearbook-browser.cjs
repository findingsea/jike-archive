'use strict';
const path = require('node:path');

// No registry, shell lookup or crawling user profiles. Explicit paths take precedence.
function candidates(platform, env = process.env, explicit) {
  if (explicit) return [explicit];
  const bins = [env.JIKE_CHROME];
  if (platform === 'win32') {
    for (const root of [env.ProgramW6432, env.ProgramFiles, env['ProgramFiles(x86)'], env.LOCALAPPDATA]) {
      if (!root || !path.win32.isAbsolute(root)) continue;
      for (const suffix of ['Microsoft/Edge/Application/msedge.exe', 'Google/Chrome/Application/chrome.exe', 'Chromium/Application/chrome.exe']) bins.push(path.win32.join(root, suffix));
    }
  } else if (platform === 'darwin') {
    for (const base of ['/Applications', ...(env.HOME ? [path.join(env.HOME,'Applications')] : [])]) {
      for (const app of ['Google Chrome','Microsoft Edge','Chromium']) bins.push(`${base}/${app}.app/Contents/MacOS/${app}`);
    }
  } else {
    bins.push('/usr/bin/google-chrome','/usr/bin/chromium','/usr/bin/chromium-browser');
  }
  return [...new Set(bins.filter(Boolean))];
}
module.exports = {candidates};
