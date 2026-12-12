// Wails の画面は、Windows では WebView2（Edge）なので userAgent に Windows が入る
export const IS_WINDOWS = navigator.userAgent.includes('Windows');

// ⌘ / Ctrl + Enter で確定するときの、キーの書き方
export const MOD_KEY = IS_WINDOWS ? 'Ctrl' : '⌘';

// git などを入れるのに使う道具。Go の packageManager と同じ名前
export const PACKAGE_MANAGER = IS_WINDOWS ? 'winget' : 'brew';

// パスの最後の部分。Windows のパスは \ で区切られる
export const baseName = (path: string) => path.split(/[\\/]/).pop();
