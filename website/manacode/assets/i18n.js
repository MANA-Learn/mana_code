// Authored translations. Original HTML provides the Chinese/no-script fallback.
const underline = '<svg viewBox="0 0 290 20" aria-hidden="true"><path d="M3 14 Q135 -3 286 11"/></svg>';
const downIcon = '<svg viewBox="0 0 20 20" aria-hidden="true"><path d="M10 2v11m-4-4 4 4 4-4M3 14v4h14v-4"/></svg>';
const translations = [
  ...(typeof manualTranslations === 'undefined' ? [] : manualTranslations),
  ...(typeof betaTranslations === 'undefined' ? [] : betaTranslations),
  ['title', 'MANA Code — A focused workspace for coding with agents', 'MANA Code — AIエージェントとつくる、軽快なワークスペース'],
  ['meta[name="description"]', 'MANA Code is a lightweight native workspace for coding with agents. Bring projects, isolated sessions, code review and Ghostty terminals together. Use Claude Code, Codex or your own CLI.', 'MANA Codeは、AIエージェントと開発するための軽量なネイティブワークスペースです。複数のプロジェクト、独立セッション、コードレビュー、Ghosttyターミナルをひとつのウィンドウに。Claude Code、Codex、任意のCLIに対応。', 'content'],
  ['meta[property="og:title"]', 'MANA Code — Build lighter. Stay focused.', 'MANA Code — 身軽に、創造に集中。', 'content'],
  ['meta[property="og:description"]', 'A small native workspace for agent-driven coding, diffs and review. Explore the MIT-licensed source and build for your desktop.', 'エージェント開発、差分確認、レビューのための小さなネイティブワークスペース。MITライセンスのソースから構築できます。', 'content'],
  ['.skip', 'Skip to content', '本文へスキップ'],
  ['.header .brand', 'MANA Code home', 'MANA Code ホーム', 'aria-label'],
  ['.header nav', 'Main navigation', 'メインナビゲーション', 'aria-label'],
  ['.header nav a:nth-child(1)', 'Workflow', 'ワークフロー'],
  ['.header nav a:nth-child(2)', 'Features', '機能'],
  ['.header nav a[href="#faq"]', 'FAQ', 'よくある質問'],
  ['.header .nav-home', 'MANA home ↗', 'MANA 公式サイト ↗'],
  ['.header > .button', 'GitHub source <span aria-hidden="true">↗</span>', 'GitHubソース <span aria-hidden="true">↗</span>'],
  ['.language-switch', 'Choose language', '言語を選択', 'aria-label'],
  ['.release', '<span class="status-dot"></span> MANA Code · MIT <span class="release-separator">/</span> 1.0.0 Alpha 1 · Pre-release <span aria-hidden="true">↗</span>', '<span class="status-dot"></span> MANA Code · MIT <span class="release-separator">/</span> 1.0.0 Alpha 1 · プレリリース <span aria-hidden="true">↗</span>'],
  ['.hero h1', `Build lighter.<br> Stay <span class="word-focus">focused${underline}</span>.`, `身軽に、<br>創造に<span class="word-focus">集中${underline}</span>。`],
  ['.hero-copy', 'Let your agents code. Keep the big picture.<br>Projects, terminals and code review, together in one lightweight native workspace.', 'コードはエージェントに。全体を見渡すのは、あなたに。<br>プロジェクト、ターミナル、レビューを、軽量なネイティブワークスペースに。'],
  ['.actions .button', 'Browse source on GitHub <span aria-hidden="true">↗</span>', 'GitHubでソースを見る <span aria-hidden="true">↗</span>'],
  ['.actions .text-link', 'Why MANA Code <span aria-hidden="true">↘</span>', 'MANA Codeを作った理由 <span aria-hidden="true">↘</span>'],
  ['.hero-note', 'Native desktop · Complete candidates ≈ 23–26 MB · Bring your own agent CLI', 'ネイティブアプリ · 候補アプリ全体で約23–26 MB · お好きなエージェントCLIで'],
  ['.demo-grid', 'Illustrative workflow: two isolated sessions, a code diff and a terminal', 'ワークフローのイメージ：2つの独立セッション、コード差分、ターミナル', 'aria-label'],
  ['.demo-session.active', '<span class="session-dot"></span> Improve sign-in <small>Codex · session / 01</small>', '<span class="session-dot"></span> ログインを改善 <small>Codex · session / 01</small>'],
  ['.demo-session:not(.active)', '<span class="session-dot amber"></span> Review API changes <small>Claude Code · session / 02</small>', '<span class="session-dot amber"></span> APIの変更をレビュー <small>Claude Code · session / 02</small>'],
  ['.demo-side-bottom', '⌘ &nbsp; One project. Many possibilities.', '⌘ &nbsp; ひとつのプロジェクト、広がる可能性。'],
  ['.demo-review', '<span>⊕</span> Understand each change. Decide what comes next.', '<span>⊕</span> 変更を見極めて、次の一歩を決める。'],
  ['.terminal-content p.terminal-muted', '› Add session checks to the sign-in flow', '› ログイン処理にセッション確認を追加'],
  ['.preview-caption', 'Illustrative workflow, not a live screenshot. See real app screenshots below.', '上はワークフローのイメージです。実際のアプリ画面は下でご覧いただけます。'],
  ['.compatibility > span', 'Works with tools you know', '使い慣れたツールと一緒に'],
  ['.compatibility p', 'Install and sign in to your CLI, then launch it in a session.', 'CLIをインストールしてログインすれば、セッションから起動できます。'],
  ['.section-intro h2', 'From idea to diff.<br>Keep your train of thought.', 'アイデアから変更まで、<br>思考を途切れさせずに。'],
  ['.section-intro > p:last-child', 'Your agents work in their own sessions.<br>You organize, review and decide in one window.', 'エージェントは、それぞれのセッションで作業。<br>あなたはひとつのウィンドウで整理し、確認し、判断できます。'],
  ['.steps article:nth-child(1) h3', 'Give every task its own space', 'タスクごとに、専用のスペースを'],
  ['.steps article:nth-child(1) p', 'Organize sessions in separate Git worktrees so tasks can progress independently. Keep projects in one window or several, with session and layout restoration.', '独立したGit worktreeでセッションを管理し、複数のタスクを並行して進められます。プロジェクトは同じウィンドウにも別々のウィンドウにも。レイアウトとセッションの状態も復元できます。'],
  ['.steps article:nth-child(2) h3', 'Come back when attention is needed', '気づいてほしいときに、気づける'],
  ['.steps article:nth-child(2) p', 'Background terminal bells and OSC notifications highlight the relevant project and session. Next attention takes you to a terminal that needs attention; clear its reminder when you have handled it.', 'バックグラウンドのbellやOSC通知で、該当するプロジェクトとセッションを表示。「Next attention」で確認が必要なターミナルに移動し、対応を終えたら通知を解除できます。'],
  ['.steps article:nth-child(3) h3', 'See every change clearly', '変更の一つひとつを、確かめる'],
  ['.steps article:nth-child(3) p', 'Session diffs refresh automatically, with inline or side-by-side views. Word-level highlights and hunk staging connect your review to the next commit.', 'セッションごとのdiffを自動更新。インライン表示と左右比較を切り替えられます。単語単位の強調やhunk単位のステージングで、レビューから次のコミットへ。'],
  ['#features h2', 'Lightweight. Fully in your flow.', '軽くて、手になじむ。'],
  ['#features .section-heading > p', 'From files to terminals, local to remote.<br>Your everyday tools, within reach.', 'ファイルからターミナル、ローカルからリモートまで。<br>いつもの開発に必要なものを、すぐ手の届く場所に。'],
  ['.feature:nth-child(1) h3', 'Native by design', 'ネイティブだから、自然に'],
  ['.feature:nth-child(1) p', 'Built with Go, native MyGo UI and libghostty-vt. The complete Windows app is about 25.2 MB, including native libraries, resources and licenses.', 'Go、MyGoのネイティブUI、libghostty-vtを採用。Windows版はネイティブライブラリ、リソース、ライセンスを含め、アプリ全体で約25.2 MBです。'],
  ['.size-art > span', 'Complete Windows app / excludes user data', 'Windowsアプリ全体 / ユーザーデータを除く'],
  ['.feature:nth-child(2) h3', 'Your terminal, your workspace', 'ターミナルが、作業の中心に'],
  ['.feature:nth-child(2) p', 'Keep terminals in the bottom panel or in editor tabs. Use multiple tabs, paste files and screenshots, and connect your preferred agent CLI.', 'ターミナルは下部パネルにも、エディターのタブにも配置できます。複数タブ、ファイルやスクリーンショットの貼り付けに対応。お好きなエージェントCLIと組み合わせて使えます。'],
  ['.feature:nth-child(3) h3', 'Remote, within reach', 'リモートも、すぐ目の前に'],
  ['.feature:nth-child(3) p', 'Use your system OpenSSH to browse remote files, run terminals and review session diffs. Port forwarding and reconnection are supported, too.', 'システムのOpenSSHを使い、リモートのファイル閲覧、ターミナル操作、セッションのdiff確認ができます。ポート転送と再接続にも対応しています。'],
  ['.ssh-art span:first-child', 'Local', 'ローカル'],
  ['.ssh-art span:last-child', 'Remote', 'リモート'],
  ['.feature:nth-child(4) h3', 'Keep your familiar editing flow', 'いつもの編集の感覚で'],
  ['.feature:nth-child(4) p', 'Quick Open, project-wide search and replace, basic Vim, split views and mixed tabs. Preview Markdown, images and SVG files as you turn ideas into more than code.', 'クイックオープン、全体検索・置換、基本的なVim操作、分割表示、ファイルとターミナルの混在タブに対応。Markdownのライブプレビューや画像・SVG表示で、コード以外の成果物も確認できます。'],
  ['.key-row span:nth-of-type(1)', 'Quick Open', 'クイックオープン'],
  ['.key-row span:nth-of-type(2)', 'Search project', 'プロジェクト内検索'],
  ['.feature:nth-child(5) h3', 'Make it feel like yours', 'あなたの使いやすさに'],
  ['.feature:nth-child(5) p', 'Choose light, dark or system appearance and a range of themes. Main interfaces support English, Japanese, Simplified and Traditional Chinese, and Spanish, with customizable shortcuts.', 'ライト・ダーク・システム連動の外観と、複数のテーマを用意。主要な画面は英語、日本語、簡体字・繁体字中国語、スペイン語に対応し、ショートカットも変更できます。'],
  ['.screens-section h2', 'See the code. See the whole picture.', 'コードも、全体像も、見渡せる。'],
  ['.screens-section .section-heading > p', 'Real app screenshots · Earlier development builds<br>The current Beta may look slightly different.', '実際のアプリ画面 · 以前の開発版<br>現在のBetaとは表示が一部異なる場合があります。'],
  ['.screenshot-tabs', 'Choose an app screenshot', 'アプリのスクリーンショットを選択', 'aria-label'],
  ['[data-image="workspace.png"]', 'Sessions & terminals', 'セッションとターミナル'],
  ['[data-image="review.png"]', 'Code review', 'コードレビュー'],
  ['[data-image="preview.png"]', 'Markdown preview', 'Markdownプレビュー'],
  ['[data-image="workspace.png"]', 'MANA Code 0.35 screenshot: project rail, code editor and terminal in split columns', 'MANA Code 0.35の実際の画面：プロジェクトバー、コード編集、ターミナルの分割表示', 'data-alt'],
  ['[data-image="review.png"]', 'MANA Code 0.41 screenshot: code diff and staging controls', 'MANA Code 0.41の実際の画面：コード差分とステージング操作', 'data-alt'],
  ['[data-image="preview.png"]', 'MANA Code 0.6 screenshot: Markdown preview and basic Vim', 'MANA Code 0.6の実際の画面：Markdownプレビューと基本的なVim操作', 'data-alt'],
  ['#download h2', 'Previous Windows<br>release.', '従来の<br>Windows版。'],
  ['#download > div:first-child > p:last-child', 'Historical Windows downloads remain here.<br>Use GitHub for the current source and build instructions.', '以前のWindows配布物はこちら。<br>現在のソースとビルド手順はGitHubをご覧ください。'],
  ['.download-button', 'Download installer <span>↓</span>', 'インストーラーを入手 <span>↓</span>'],
  ['.portable', 'Or get the portable ZIP ↗', 'ZIPポータブル版はこちら ↗'],
  ['.download-note', 'This is an unsigned Beta. Windows may show an unknown publisher warning. Check the download source and <a href="download/SHA256SUMS.txt">SHA-256</a>. The complete app is about 25.2 MB; install Git, SSH and your agent CLI separately.', '現在は未署名のBeta版です。Windowsで発行元が不明と表示される場合があります。入手元と<a href="download/SHA256SUMS.txt">SHA-256</a>をご確認ください。アプリ全体は約25.2 MBです。Git、SSH、エージェントCLIは別途インストールしてください。'],
  ['.other-platforms small', 'Validation in progress · Downloads not yet available', '検証中のため、ダウンロードは準備中です'],
  ['.faq h2', 'Before you begin.', 'はじめる前に。'],
  ['.questions details:nth-child(1) summary', 'How does MANA Code work with agent CLIs?', 'エージェントCLIとは、どう連携しますか？'],
  ['.questions details:nth-child(1) p', 'MANA Code provides files, Git diffs, terminals and isolated sessions. Use Claude Code, Codex or a custom CLI you have installed and signed in to. Models, accounts and usage costs are managed by your CLI and provider. Downloading the app does not include model credits.', 'MANA Codeは、ファイル、Git差分、ターミナル、独立セッションを提供します。インストール・ログイン済みのClaude Code、Codex、任意のCLIをご利用ください。モデル、アカウント、利用料金は各CLIやサービス側で管理されます。アプリにモデルの利用枠は含まれていません。'],
  ['.questions details:nth-child(2) summary', 'How do I install it or switch from the portable version?', 'インストールやポータブル版からの移行方法は？'],
  ['.questions details:nth-child(2) p', 'Run the EXE installer and choose an installation folder. For the portable version, extract the entire ZIP and run MANA.exe, keeping its DLL and licenses folder together. Save your files and close all windows before changing versions. Keep your existing app state and session worktrees.', 'EXEインストーラーを実行し、画面の案内に沿って保存先を選びます。ポータブル版はZIP全体を展開してMANA.exeを実行し、同じフォルダーのDLLとlicensesフォルダーを残してください。バージョンを変更する前にファイルを保存し、すべてのウィンドウを終了してください。既存のアプリ状態とセッションのworktreeは保持してください。'],
  ['.questions details:nth-child(3) summary', 'Will parallel tasks affect the source project?', '複数のタスクは元のプロジェクトに影響しますか？'],
  ['.questions details:nth-child(3) p', 'Managed sessions create separate Git worktrees from the repository HEAD. Uncommitted source files are not copied automatically. Rollback and staging include scope checks and safeguards. Still, stop related writers and review the prompts before rolling back.', '管理対象のセッションは、リポジトリのHEADから独立したGit worktreeを作成します。元のディレクトリにある未コミットの内容は、自動では引き継ぎません。変更の取り消しやステージングには範囲の確認と保護機能があります。取り消し前には関連する書き込み処理を止め、操作の案内を確認してください。'],
  ['.questions details:nth-child(4) summary', 'Is this a stable release?', '正式な安定版として使えますか？'],
  ['.questions details:nth-child(4) p', 'This is a Beta available for testing. Native Windows functionality has been verified on a real device; continued-use and platform testing are ongoing. Production auto-update is not configured. New macOS and Linux builds still need device validation and are not offered here. Full LSP, a debugger and a plugin marketplace are outside the current phase-one scope.', '現在は試用可能なBeta版です。Windowsのネイティブ機能は実機で検証済みですが、継続利用や各プラットフォームの検証は進行中です。本番向けの自動更新は未設定です。新しいmacOS・Linux版は対応する実機での検証が未完了のため、ここでは配布していません。完全なLSP、デバッガー、プラグインマーケットは現在の第1段階の範囲外です。'],
  ['.questions details:nth-child(5) summary', 'Where can I find the source and third-party licenses?', 'ソースコードと第三者ライセンスはどこで確認できますか？'],
  ['.questions details:nth-child(5) p', 'MANA Code is MIT-licensed. Phase one uses Mayoi as its feature and implementation baseline, with MyGo and Ghostty. Complete distributions retain copyright, provenance and third-party licenses. Explore the <a href="https://github.com/MANA-Learn/mana_code">source on GitHub ↗</a>.', 'MANA CodeはMITライセンスです。第1段階はMayoiを機能・実装の基準とし、MyGoとGhosttyを利用しています。配布物には著作権表示、出典、第三者ライセンスを含めています。<a href="https://github.com/MANA-Learn/mana_code">GitHubのソースコード ↗</a>もご覧いただけます。'],
  ['footer > p', 'A little space for your next creation.', '創造に集中できる、あなたのスペース。'],
  ['footer > div a:first-child', 'MANA home ↗', 'MANA 公式サイト ↗'],
  ['footer > div a:last-child', 'Contact ↗', 'お問い合わせ ↗'],
  ['footer > small', '© 2026 MANA. Built with care.<br>With thanks to the Mayoi, MyGo and Ghostty open-source contributors.', '© 2026 MANA. Built with care.<br>Mayoi、MyGo、Ghosttyのオープンソース貢献者の皆さまに感謝します。'],
];

const localizedNodes = translations.flatMap(([selector, en, ja, attribute]) => {
  const elements = [...document.querySelectorAll(selector)];
  if (!elements.length) throw new Error(`Missing translation target: ${selector}`);
  return elements.map(element => ({ element, attribute, values: { zh: attribute ? element.getAttribute(attribute) : element.innerHTML, en, ja } }));
});
const languageKey = 'mana-code-site-language';
const supported = ['zh', 'en', 'ja'];

function browserLanguage(languages) {
  for (const language of languages) {
    const base = String(language).toLowerCase().split(/[-_]/)[0];
    if (supported.includes(base)) return base;
  }
  return 'en';
}

function preferredLanguage() {
  const requested = new URLSearchParams(location.search).get('lang');
  if (supported.includes(requested)) return requested;
  try {
    const saved = localStorage.getItem(languageKey);
    if (supported.includes(saved)) return saved;
  } catch { /* Browser-language selection still works when storage is unavailable. */ }
  return browserLanguage(navigator.languages?.length ? navigator.languages : [navigator.language]);
}

function setLanguage(language, remember = false) {
  if (!supported.includes(language)) return;
  document.documentElement.lang = language === 'zh' ? 'zh-CN' : language;
  localizedNodes.forEach(({element, attribute, values}) => {
    if (attribute) element.setAttribute(attribute, values[language]);
    else element.innerHTML = values[language];
  });
  document.querySelectorAll('[data-language]').forEach(button => {
    button.setAttribute('aria-pressed', String(button.dataset.language === language));
  });
  const selected = document.querySelector('[data-image][aria-pressed="true"]');
  document.getElementById('product-shot').alt = selected.dataset.alt;
  if (remember) {
    try { localStorage.setItem(languageKey, language); } catch { /* Switching works without storage. */ }
    const url = new URL(location.href);
    url.searchParams.set('lang', language);
    history.replaceState(null, '', url);
  }
}

document.querySelectorAll('[data-language]').forEach(button => {
  button.addEventListener('click', () => setLanguage(button.dataset.language, true));
});
setLanguage(preferredLanguage());
