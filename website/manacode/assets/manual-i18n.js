// Authored guide translations; Chinese and no-script content lives in index.html.
const manualTranslations = [
  [
    "[data-guide=\"nav\"]",
    "User guide",
    "使い方ガイド"
  ],
  [
    "[data-guide=\"hero\"]",
    "Read the user guide ↗",
    "使い方ガイドを読む ↗"
  ],
  [
    "[data-guide=\"title\"]",
    "From first launch<br>to a reviewed change.",
    "初めての起動から、<br>変更のレビューまで。"
  ],
  [
    "[data-guide=\"intro\"]",
    "MANA Code is a lightweight native workspace for coding with agents. You define the task and assess the result; your agent works in a terminal. Files, isolated sessions, diffs and notifications keep the work visible. You can also edit files, search code and review Git changes without running an agent.",
    "MANA Codeは、エージェントと開発するための軽量なネイティブワークスペースです。あなたがタスクを決め、結果を判断し、エージェントがターミナルで作業します。ファイル、独立セッション、差分、通知で進行状況を確認できます。エージェントを起動せず、編集・検索・Gitレビューだけにも使えます。"
  ],
  [
    "[data-guide=\"scope\"]",
    "This guide covers the public <strong>Windows x64 0.42.0-beta.1</strong> download. English command names help you locate actions. The repository manual may describe later changes; follow the build you actually downloaded. macOS / Linux downloads are not offered here. Changing this page’s language does not change the app language.",
    "このガイドは公開中の<strong>Windows x64 0.42.0-beta.1</strong>が対象です。操作を探しやすいように英語のコマンド名を併記しています。リポジトリの手順書には後続版の変更が含まれる場合があります。実際のバージョンをご確認ください。ここではmacOS / Linux版は配布していません。Webページの言語とアプリの言語は別です。"
  ],
  [
    "[data-guide=\"purpose-title\"]",
    "01 · What can you use it for?",
    "01 · どんな作業に使える？"
  ],
  [
    "[data-guide=\"purpose-body\"]",
    "<ul><li><strong>One agent, one change:</strong> create a dedicated session for a fix, feature or refactor. Read code, watch the terminal and review results in one window.</li><li><strong>Several tasks in progress:</strong> keep tasks in separate worktrees, switch projects and use notifications to find terminals that need a reply.</li><li><strong>Compare approaches:</strong> create two sessions from the same HEAD, try each implementation and review their diffs separately.</li><li><strong>Edit and review:</strong> search callers, preview Markdown, inspect SCM, stage and commit without starting a model.</li></ul><p>Install and sign in to Claude Code, Codex or your custom CLI separately. Your CLI and provider manage models, accounts and charges. The app does not include model credits.</p>",
    "<ul><li><strong>1つの変更を1つのエージェントで：</strong>修正・機能追加・リファクタリングごとに専用セッションを作り、コード・ターミナル・レビューを同じウィンドウで確認します。</li><li><strong>複数タスクを並行して：</strong>タスクごとにworktreeを分け、プロジェクトを切り替え、通知から返信が必要なターミナルへ移動します。</li><li><strong>2つの案を比較：</strong>同じHEADから2つのセッションを作り、それぞれの実装と差分を確認します。</li><li><strong>編集とレビューだけでも：</strong>呼び出し元の検索、Markdownプレビュー、SCMの確認、ステージングとコミットができます。</li></ul><p>Claude Code、Codex、任意のCLIは別途インストール・ログインしてください。モデル・アカウント・料金はCLIとサービス側で管理されます。アプリにモデルの利用枠は含まれていません。</p>"
  ],
  [
    "[data-guide=\"start-title\"]",
    "02 · Install and get started in five minutes",
    "02 · インストールと最初の5分"
  ],
  [
    "[data-guide=\"start-body\"]",
    "<ol><li><strong>Install the app.</strong> Download the EXE here and follow the installer, or extract the entire ZIP and run <code>MANA Code/MANA.exe</code>. Keep native libraries, resources and <code>licenses</code> together. This Beta is unsigned; verify the source and the SHA-256 in the download section.</li><li><strong>Prepare tools.</strong> Local Git features need system Git; Remote SSH needs OpenSSH. Install and sign in to your agent CLI separately. The demo needs no model account.</li><li><strong>Try the demo.</strong> Choose <strong>Create demo</strong> for a sample repository and two isolated sessions. Use <strong>Run demo agent</strong> to watch Changes and notifications. It makes no paid model requests.</li><li><strong>Open a file.</strong> In <strong>Files</strong>, click <code>README.md</code>. Edit and save, then use <strong>Toggle Preview</strong> for Markdown.</li><li><strong>Review a change.</strong> Select a session and inspect Changes in inline or side-by-side view. Check the scope before trying staging or rollback in the demo.</li><li><strong>Open your project.</strong> Use <strong>File → Open Folder…</strong> and create a task session as described below.</li></ol>",
    "<ol><li><strong>アプリをインストール。</strong>EXEをダウンロードして案内に従うか、ZIP全体を展開して<code>MANA Code/MANA.exe</code>を起動します。ネイティブライブラリ・リソース・<code>licenses</code>は一緒に保管してください。未署名Betaのため、入手元とダウンロード欄のSHA-256をご確認ください。</li><li><strong>ツールを準備。</strong>Git機能にはシステムのGit、Remote SSHにはOpenSSHが必要です。CLIは別途インストール・ログインしてください。デモにモデルのアカウントは不要です。</li><li><strong>デモを作成。</strong><strong>Create demo</strong>でサンプルと2つの独立セッションを作成。<strong>Run demo agent</strong>でChangesの更新と通知を確認します。有料モデルへのリクエストは行いません。</li><li><strong>ファイルを開く。</strong><strong>Files</strong>から<code>README.md</code>をクリック。編集・保存し、<strong>Toggle Preview</strong>でMarkdownを確認します。</li><li><strong>変更をレビュー。</strong>セッションのChangesでインライン／左右比較を切り替えます。範囲を確認し、デモでステージングや取り消しを試します。</li><li><strong>自分のプロジェクトへ。</strong><strong>File → Open Folder…</strong>でリポジトリを開き、次の手順でタスクのセッションを作ります。</li></ol>"
  ],
  [
    "[data-guide=\"sessions-title\"]",
    "03 · Open a project and create an isolated session",
    "03 · プロジェクトと独立セッション"
  ],
  [
    "[data-guide=\"sessions-body\"]",
    "<p>Use <strong>File → Open Folder…</strong> to choose an existing project. The project rail switches repositories; Files / Search / SCM expose files, search and Git. The center holds file, diff, image and terminal tabs; a terminal panel can sit below.</p><p>The repository needs an initial commit. Open <strong>Sessions</strong>; if project navigation is collapsed, click <strong>+ (Projects and sessions)</strong>. Choose <strong>New isolated session</strong> under the intended project and check its name and working directory.</p><p>Each managed session creates its own Git worktree from <strong>HEAD</strong>. Uncommitted source changes are not copied automatically. Decide whether to save and commit a baseline first. External commands run in the source directory still modify that directory; check the terminal directory before starting.</p>",
    "<p><strong>File → Open Folder…</strong>で既存のプロジェクトを選びます。左のプロジェクトバーでリポジトリを切り替え、Files / Search / SCMでファイル・検索・Gitを操作します。中央にはファイル・差分・画像・ターミナルのタブ、下部にはターミナルパネルを置けます。</p><p>リポジトリには初回コミットが必要です。<strong>Sessions</strong>を開き、ナビゲーションが閉じている場合は<strong>+（Projects and sessions）</strong>をクリック。対象プロジェクトの<strong>New isolated session</strong>で名前と作業ディレクトリを確認します。</p><p>管理対象のセッションは<strong>HEAD</strong>から独立したGit worktreeを作ります。元の未コミット変更は自動で引き継ぎません。必要なら先に元のプロジェクトで保存・コミットしてください。元のディレクトリで実行する外部コマンドは元のファイルを変更するため、起動前に作業ディレクトリを確認します。</p>"
  ],
  [
    "[data-guide=\"agent-title\"]",
    "04 · Configure and launch an agent or shell",
    "04 · エージェントとターミナルの起動"
  ],
  [
    "[data-guide=\"agent-body\"]",
    "<p>First verify in a system terminal that your CLI is installed, runnable and signed in. In MANA’s agent configuration, enter its command and arguments (for example <code>codex</code> or <code>claude</code>), check that the working directory belongs to the intended session, then use <strong>Launch agent</strong>. Keep model secrets out of project documentation.</p><p>Use <strong>Open shell</strong> for Git, tests or a development server. A terminal can sit below the editor or move into an editor tab; moving a running tab keeps its process. Whether pasted files or screenshots become attachments depends on the CLI.</p><p>Check running tasks before closing a terminal or window. Restoring the window and tabs does not restore the original shell or agent process; restart it explicitly when needed.</p>",
    "<p>まずシステムのターミナルでCLIのインストール・実行・ログインを確認します。MANAのエージェント設定でコマンドと引数（例：<code>codex</code>、<code>claude</code>）を入力し、作業ディレクトリが対象セッションであることを確かめて<strong>Launch agent</strong>を実行。モデルの秘密情報をプロジェクトの説明に書かないでください。</p><p>Git・テスト・開発サーバーには<strong>Open shell</strong>を使えます。ターミナルは下部やエディターのタブに配置でき、実行中のタブを移動してもプロセスは継続します。ファイルや画像が添付として扱われるかはCLIによります。</p><p>閉じる前にタスクを確認してください。ウィンドウやタブの復元は、元のshellやエージェントのプロセス復元ではありません。必要に応じて明示的に再起動します。</p>"
  ],
  [
    "[data-guide=\"attention-title\"]",
    "05 · Manage attention across tasks",
    "05 · 複数タスクの通知を扱う"
  ],
  [
    "[data-guide=\"attention-body\"]",
    "<p>A bell or OSC notification from a background terminal marks the corresponding project and session. Use <strong>Next attention</strong> to reach the next target. Read its output to decide whether it needs input, review or troubleshooting.</p><p>Viewing a terminal keeps the notification. After handling it, click the terminal toolbar checkmark <strong>Mark terminal handled</strong>, or run <strong>Mark Terminal Handled</strong> in the command palette. A session card’s <strong>Mark handled</strong> clears that session and its associated shell notifications.</p><p>A plain bell means “needs attention”; it does not prove completion, success or a request for input.</p>",
    "<p>バックグラウンドのターミナルがbellやOSC通知を送ると、該当プロジェクトとセッションに通知が表示されます。<strong>Next attention</strong>で次の対象へ移動し、出力を読んで入力・レビュー・エラー対応のどれが必要か判断します。</p><p>見るだけでは通知は消えません。対応後、ターミナルのチェックボタン<strong>Mark terminal handled</strong>か、コマンドパレットの<strong>Mark Terminal Handled</strong>を使います。セッションの<strong>Mark handled</strong>は、そのセッションと関連shellの通知を消します。</p><p>通常のbellは「確認が必要」という意味で、完了・成功・入力待ちを保証しません。</p>"
  ],
  [
    "[data-guide=\"review-title\"]",
    "06 · Review, stage and commit changes",
    "06 · 差分のレビューとコミット"
  ],
  [
    "[data-guide=\"review-body\"]",
    "<p>Select the right session and open <strong>Changes</strong> or a diff tab. Switch between inline and side-by-side layouts, with word highlights, folded context and wrapping. Diffs refresh as files change. Session diffs use the task baseline; source-directory <strong>SCM</strong> shows the source repository’s state.</p><dl><dt>Stage / Unstage</dt><dd>Add or remove hunks, files or selected batches from the Git index. Unstage keeps working-file edits. Saving a file does not stage it.</dd><dt>Commit / Push</dt><dd>Inspect the staged content and branch before Commit creates a local commit. Push sends it to the configured remote. Bringing session work back to the source branch still requires an explicit Git merge workflow.</dd><dt>Review comments</dt><dd>Record issues near relevant lines, navigate, copy or prepare them for a selected terminal. Check the target and text before sending.</dd></dl><p>A file can contain both staged and unstaged changes. If Git is locked or HEAD, the index or files have changed, resolve writers and conflicts before refreshing the preview.</p>",
    "<p>対象セッションの<strong>Changes</strong>か差分タブを開きます。インライン／左右比較、単語強調、文脈の折りたたみ、折り返しを使って確認します。ファイルの変更で差分は自動更新されます。セッションの差分はタスクの基準、元の<strong>SCM</strong>は元リポジトリの状態を示します。</p><dl><dt>Stage / Unstage</dt><dd>hunk・ファイル・選択した変更をGit indexへ追加／除外します。Unstageでも作業ファイルの変更は残ります。保存とStageも別です。</dd><dt>Commit / Push</dt><dd>ステージ内容とブランチを確認してCommitでローカルコミットを作成。Pushで設定済みのリモートへ送信します。セッションの成果を元のブランチへ戻すには、明示的なGitのマージ手順が必要です。</dd><dt>レビューコメント</dt><dd>該当行に問題を記録し、移動・コピー・対象ターミナルへの送信準備ができます。送信前に対象と内容を確認します。</dd></dl><p>同じファイルにステージ済み・未ステージの変更が共存することがあります。ロックやHEAD・index・ファイルの変更が通知されたら、書き込み元や競合を解決してから再確認します。</p>"
  ],
  [
    "[data-guide=\"rollback-title\"]",
    "07 · Roll back and recover changes",
    "07 · 変更の取り消しと復元"
  ],
  [
    "[data-guide=\"rollback-body\"]",
    "<p><strong>Revert / Discard</strong> modifies working files and can remove uncommitted work. A hunk revert handles a range; whole-session rollback uses MANA’s managed-session checkpoints. Source SCM Discard is a separate operation.</p><ol><li>Check the project, session, file and preview scope.</li><li>Stop the agent and other writers in that scope; save or resolve unsaved buffers.</li><li>Perform the rollback. If a safeguard rejects it, preserve the state and resolve the cause. Do not force-delete Git locks or app state.</li><li>Use available Undo or recovery records if needed. Recovery checks the current state again; later edits can prevent a direct undo.</li></ol><p>Whole-session checkpoints support ordinary files up to 16 MiB each and 64 MiB total. Special links, submodules and conflicted indexes do not support full group recovery. Rollback does not restore model context, databases or external services.</p>",
    "<p><strong>Revert / Discard</strong>は作業ファイルを変更し、未コミットの内容を失う場合があります。hunkの取り消しは一部分、セッション全体の取り消しはMANA管理セッションのチェックポイントが対象です。元のSCMのDiscardとは別操作です。</p><ol><li>プロジェクト・セッション・ファイル・プレビューの範囲を確認します。</li><li>対象のエージェントと書き込み処理を停止し、未保存内容を保存・整理します。</li><li>取り消しを実行します。保護機能が拒否したら状態を保持して原因を解決し、Gitロックやアプリ状態を強制削除しないでください。</li><li>必要なら利用可能なUndoや復元記録を使います。現在の状態を再確認するため、後続の編集によって直接の取り消しができない場合があります。</li></ol><p>チェックポイントは通常ファイルが対象で、1ファイル16 MiB、合計64 MiBまで。特殊リンク・サブモジュール・競合indexの完全な一括復元には対応しません。モデルの文脈・データベース・外部サービスも復元されません。</p>"
  ],
  [
    "[data-guide=\"editing-title\"]",
    "08 · Files, search, previews and shortcuts",
    "08 · ファイル・検索・プレビューとキー操作"
  ],
  [
    "[data-guide=\"editing-body\"]",
    "<p>Browse in <strong>Files</strong>, open files by name with Quick Open and search by content across the project. Before replacing, check whether the scope is the source or a session. Save Untitled files with Save As. Loose files outside the project do not become part of the session. Split views share text and undo history, with independent cursors and scrolling.</p><p>Use <strong>Toggle Preview</strong> for live Markdown, or open images and SVGs. Settings can enable basic Vim; full Vim plugin compatibility is outside scope. Preview is not a general browser; run your own development server for web projects.</p><div class=\"guide-table\"><table><caption>Default shortcuts (Ctrl on Windows / Linux; ⌘ on macOS)</caption><thead><tr><th scope=\"col\">Action</th><th scope=\"col\">Shortcut</th></tr></thead><tbody><tr><td>Quick Open / Command palette</td><td>Ctrl P / Ctrl Shift P</td></tr><tr><td>Save / Undo</td><td>Ctrl S / Ctrl Z</td></tr><tr><td>Search project / Replace</td><td>Ctrl Shift F / Ctrl Shift H</td></tr><tr><td>Toggle Markdown preview</td><td>Ctrl Shift V</td></tr><tr><td>Settings</td><td>Ctrl ,</td></tr></tbody></table></div><p>Custom bindings, Vim and focus can change key behavior. Terminals and input fields have their own shortcut priorities.</p>",
    "<p><strong>Files</strong>で閲覧、クイックオープンで名前検索、全体検索で内容を探します。置換前に元のディレクトリかセッションかを確認。UntitledはSave Asで保存します。プロジェクト外のLoose filesは自動でセッションに入りません。分割表示は本文とUndo履歴を共有し、カーソル・スクロールは独立しています。</p><p>Markdownは<strong>Toggle Preview</strong>でライブ表示でき、画像・SVGも開けます。設定で基本的なVimを有効にできますが、Vimプラグイン全体の互換性は対象外です。プレビューは汎用ブラウザーではないため、Web開発では自分で開発サーバーを起動します。</p><div class=\"guide-table\"><table><caption>既定のキー操作（Windows / LinuxはCtrl、macOSは⌘）</caption><thead><tr><th scope=\"col\">操作</th><th scope=\"col\">キー</th></tr></thead><tbody><tr><td>クイックオープン / コマンドパレット</td><td>Ctrl P / Ctrl Shift P</td></tr><tr><td>保存 / Undo</td><td>Ctrl S / Ctrl Z</td></tr><tr><td>全体検索 / 置換</td><td>Ctrl Shift F / Ctrl Shift H</td></tr><tr><td>Markdownプレビュー</td><td>Ctrl Shift V</td></tr><tr><td>設定</td><td>Ctrl ,</td></tr></tbody></table></div><p>独自キー設定・Vim・フォーカスにより動作が変わる場合があります。ターミナルと入力欄には各自のキー優先順位があります。</p>"
  ],
  [
    "[data-guide=\"remote-title\"]",
    "09 · Remote development over SSH",
    "09 · Remote SSHでの開発"
  ],
  [
    "[data-guide=\"remote-body\"]",
    "<p>Configure host aliases, keys and known_hosts in system OpenSSH, then verify a connection. The remote host needs a POSIX environment, shell, Git and common tools. Windows remote hosts are not supported.</p><p>Use <strong>File → Remote SSH → Connect to Host / Open Remote Folder</strong> to choose the host and directory. Remote files, terminals and sessions stay associated with the remote host. Use the corresponding actions for port forwarding and uploads.</p><p>After disconnection, check status before reconnecting or refreshing. A lost connection does not prove remote processes have stopped; stop writers before rollback. Long-running external-network use is still being validated.</p>",
    "<p>システムのOpenSSHでホスト別名・鍵・known_hostsを設定し、接続できることを確認。接続先にはPOSIX環境・shell・Git・一般的なツールが必要です。Windowsのリモートホストは対象外です。</p><p><strong>File → Remote SSH → Connect to Host / Open Remote Folder</strong>でホストとディレクトリを選びます。リモートのファイル・ターミナル・セッションは接続先に属します。ポート転送やアップロードは各操作を使ってください。</p><p>切断後は状態を確認して再接続・再読み込みします。切断してもリモートプロセスの停止は保証されず、取り消し前に書き込み処理を止める必要があります。外部ネットワークでの長時間利用は引き続き検証中です。</p>"
  ],
  [
    "[data-guide=\"settings-title\"]",
    "10 · Settings, data and upgrades",
    "10 · 設定・データ・バージョン変更"
  ],
  [
    "[data-guide=\"settings-body\"]",
    "<p>Open <strong>Settings</strong> to adjust theme, appearance, fonts, line height, wrapping, autosave, Vim, terminal fonts and the default diff layout, then click <strong>Apply settings</strong>. UI language is separate from agent output. Manage bindings in Keyboard shortcuts / JSONC. Fix an invalid settings file in place rather than deleting app state.</p><p>Windows state normally lives in <code>%APPDATA%\\MANA Code\\prototype</code>. It includes sessions, worktrees and recovery data; <strong>it is not a temporary cache</strong>. Before changing versions, save files, stop tasks, close all windows and back up the source repository, actual session worktrees and state. Extract the complete new package into a new directory. Production auto-update is not enabled.</p><pre><code>.\\MANA.exe --repo \"D:\\Projects\\my-project\"\n.\\MANA.exe --goto \"D:\\Projects\\my-project\\main.go:12:3\"\n.\\MANA.exe --state \"D:\\MANA-Test-State\"</code></pre><p>These open a project, locate a file at a line and column, and select separate state. Test state also holds worktrees; inspect it before deleting.</p>",
    "<p><strong>Settings</strong>でテーマ・外観・フォント・行高・折り返し・自動保存・Vim・ターミナルのフォント・既定diff表示を変更し、<strong>Apply settings</strong>を押します。UI言語とエージェントの出力は別です。Keyboard shortcuts / JSONCでキー設定を変更できます。JSONエラーは元のファイルを修正し、状態を削除して初期化しないでください。</p><p>Windowsの状態は通常<code>%APPDATA%\\MANA Code\\prototype</code>にあり、セッション・worktree・復元情報を含みます。<strong>一時キャッシュではありません。</strong>バージョン変更前に保存・タスク停止・全ウィンドウ終了を行い、元リポジトリ・実際のworktree・状態をバックアップ。新しい完全なパッケージを新規ディレクトリに展開します。本番自動更新は未設定です。</p><pre><code>.\\MANA.exe --repo \"D:\\Projects\\my-project\"\n.\\MANA.exe --goto \"D:\\Projects\\my-project\\main.go:12:3\"\n.\\MANA.exe --state \"D:\\MANA-Test-State\"</code></pre><p>順にプロジェクトを開く、行・列を指定する、独立した状態を選ぶ例です。テスト状態にもworktreeが保存されるため、削除前に確認してください。</p>"
  ],
  [
    "[data-guide=\"help-title\"]",
    "11 · Troubleshooting and feedback",
    "11 · 困ったときとフィードバック"
  ],
  [
    "[data-guide=\"help-body\"]",
    "<dl><dt>Cannot find README?</dt><dd>Choose Create demo, then click README.md in Files. A session card is not a file tree.</dd><dt>Agent fails to launch?</dt><dd>Check the CLI, login and command in a system terminal, then verify MANA’s arguments and working directory.</dd><dt>Notification stays on?</dt><dd>Run Mark Terminal Handled after handling it. Viewing alone does not clear it.</dd><dt>Rollback or save rejected?</dt><dd>Check unsaved buffers, running processes, Git locks and changes to HEAD, the index or file identity. Preserve data and errors while resolving the cause.</dd><dt>Terminal did not resume after reopening?</dt><dd>Layout restoration does not restore processes; restart explicitly.</dd></dl><p>Include the version, OS architecture, steps, expected and actual results, and whether the issue concerns the source, a session or a remote host. Share sanitized errors or screenshots, without secrets, tokens, complete user state or sensitive code.</p><p>Report through <a href=\"https://github.com/MANA-Learn/mana_code/issues\">GitHub Issues</a> or <a href=\"mailto:info@mana.tokyo\">email us</a>. Multi-day stability and some cross-app scenarios remain under validation. Full LSP, a debugger and a plugin marketplace are outside this phase.</p>",
    "<dl><dt>READMEが見つからない？</dt><dd>Create demoの後、FilesでREADME.mdをクリックします。セッションのカードはファイルツリーではありません。</dd><dt>エージェントを起動できない？</dt><dd>システムのターミナルでCLI・ログイン・コマンドを確認し、MANAの引数と作業ディレクトリを調べます。</dd><dt>通知が消えない？</dt><dd>対応後にMark Terminal Handledを実行。見るだけでは消えません。</dd><dt>取り消しや保存が拒否される？</dt><dd>未保存内容・実行中プロセス・Gitロック・HEADやindex・ファイルの実体変更を確認します。データとエラーを保持して原因を解決してください。</dd><dt>再起動後ターミナルが続かない？</dt><dd>レイアウト復元とプロセス復元は別です。明示的に再起動してください。</dd></dl><p>報告にはバージョン・OSとアーキテクチャ・手順・期待と実際の結果、および元リポジトリ／セッション／リモートのどこで起きたかを記載。秘密情報を除いたエラーや画像を添え、鍵・token・完全なユーザー状態・機密コードは送らないでください。</p><p><a href=\"https://github.com/MANA-Learn/mana_code/issues\">GitHub Issues</a>か<a href=\"mailto:info@mana.tokyo\">メール</a>でご連絡ください。複数日の安定性や一部のアプリ連携は検証中です。完全なLSP・デバッガー・プラグインマーケットは今期の対象外です。</p>"
  ],
  [
    "[data-guide=\"reference\"]",
    "Read the repository manual ↗",
    "リポジトリの詳細手順書 ↗"
  ]
];
