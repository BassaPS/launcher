# BASSAPS Launcher v1.2.2

BASSAPS 認証トークン連携（LunarCore v94 互換）と CyreneHook 内容比較更新を含む Windows x64 版です。

## 修正内容

- ローカルプロキシが、リダイレクト先のプライベートサーバー宛て `POST` ログイン API（`/hkrpg_global/account/ma-passport/api/appLoginByPassword`, `/account/ma-passport/api/appLoginByPassword`, `/hkrpg_global/mdk/shield/api/login`）限定で、Launcher ログイン済みのセッショントークン（`X-Bassaps-Launcher-Token`）を付与するよう対応しました。外部ドメインやその他パスには送信せず、不要ヘッダーは除去します。
- 展開済み CyreneHook DLL の更新判定をファイルサイズ比較から内容比較へ変更し、同サイズでも古い DLL を確実に更新するようにしました。
- Launcher の表示バージョンおよび Windows ファイル情報を 1.2.2 へ統一しました。

## ダウンロード・更新手順

1. `BASSAPSLauncher-1.2.2-windows-x64.zip` と `SHA256SUMS.txt` をダウンロードします。
2. PowerShell で以下を実行し、`SHA256SUMS.txt` の ZIP 行と一致することを確認します。

   ```powershell
   Get-FileHash -LiteralPath .\BASSAPSLauncher-1.2.2-windows-x64.zip -Algorithm SHA256
   ```

3. 起動中の旧 Launcher をトレイも含めて終了します。
4. ZIP 全体を新しいフォルダーへ展開し、`BASSAPSLauncher.exe` を起動します。ZIP 内から直接実行しないでください。
5. Launcher 上で `register.bassaps.com` のアカウントにログインしてからゲームを起動してください。

本体の自己更新は無効のため、手動更新が必要です。APPDATA 内の設定・保存アカウントは共有されます。

## 動作環境・確認範囲

Windows x64、Microsoft Edge WebView2 Runtime、起動時の管理者権限が必要です。ゲーム本体・サーバー・アカウント情報は同梱していません。

Go 全テスト（`pkg/patch-proxy` トークン付与境界テスト含む）、フロントエンド Lint／ビルド、Windows 管理者 manifest を確認済みです。

ソース: https://github.com/BassaPS/launcher
