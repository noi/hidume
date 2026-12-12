# 最新リリースの hidume を Windows にインストールする（%LOCALAPPDATA%\Programs\hidume に入る）
#   powershell -c "irm https://raw.githubusercontent.com/noi/hidume/main/install.ps1 | iex"
# 環境変数 HIDUME_VERSION にタグ（v1.2.3-rc.1 など）を入れると、そのリリースを入れる。cmd でも PowerShell でも動くよう、次のように入れる
#   powershell -c "Set-Item Env:HIDUME_VERSION v1.2.3-rc.1; irm https://raw.githubusercontent.com/noi/hidume/main/install.ps1 | iex"
#
# irm | iex で読み込んで実行するので、ファイルとして保存して実行することは考えない。
# 失敗しても、irm | iex を直接打った PowerShell のウィンドウを閉じないよう、exit ではなく throw で止める

# ダウンロードが途中で切れたときに中途半端に実行されないよう、全体を関数にして最後に呼ぶ
function Install-Hidume {
	$ErrorActionPreference = 'Stop'
	# Windows PowerShell 5.1 は、進み具合の表示があるとダウンロードがとても遅くなる
	$ProgressPreference = 'SilentlyContinue'
	# 古い Windows 10 の Windows PowerShell は TLS 1.2 を使わないことがあり、GitHub に繋がらない
	[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

	$repo = 'noi/hidume'
	# 64 ビットの Windows でだけ動く。ARM 版の Windows では x64 のものがエミュレーションで動く
	if (-not [Environment]::Is64BitOperatingSystem) {
		throw 'hidume は 64 ビットの Windows でしか動きません'
	}

	# GitHub の API は、ログインしていないと同じ IP アドレスから 1 時間に 60 回しか呼べないので使わない。
	# タグは /releases/latest のリダイレクト先（.../releases/tag/v1.2.3）から取り出す（install.sh と同じ）
	$tag = $env:HIDUME_VERSION
	if (-not $tag) {
		$response = Invoke-WebRequest -UseBasicParsing -Method Head -Uri "https://github.com/$repo/releases/latest"
		# Windows PowerShell 5.1 と PowerShell 7 で、リダイレクト先の取り方が違う
		$uri = if ($response.BaseResponse.ResponseUri) { $response.BaseResponse.ResponseUri } else { $response.BaseResponse.RequestMessage.RequestUri }
		$tag = "$uri".TrimEnd('/').Split('/')[-1]
	}
	if ($tag -notmatch '^v[0-9]') {
		throw '最新リリースが見つかりませんでした'
	}
	$name = "hidume-$tag-windows-amd64-installer.exe"
	$url = "https://github.com/$repo/releases/download/$tag/$name"

	$tmp = Join-Path ([IO.Path]::GetTempPath()) ("hidume-install-" + [Guid]::NewGuid())
	New-Item -ItemType Directory -Path $tmp | Out-Null
	try {
		$installer = Join-Path $tmp $name
		Write-Host "hidume $tag をダウンロードしています..."
		try {
			Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile $installer
		} catch {
			throw "$tag のリリースに Windows 版（$name）がありません: $_"
		}

		# リリースのワークフローが添付する $name.sha256（sha256sum の形）と合うか確かめる。
		# Windows 版を出し始めたころのリリースにはないので、そのときは確かめずに進める
		$sum = $null
		try {
			# GitHub は application/octet-stream で返し、Windows PowerShell 5.1 は Content をバイト列にするので、ファイルに落として読む
			Invoke-WebRequest -UseBasicParsing -Uri "$url.sha256" -OutFile "$installer.sha256"
			$sum = ((Get-Content -Raw -LiteralPath "$installer.sha256").Trim() -split '\s+')[0]
		} catch {
			Write-Warning "$name.sha256 がないので、チェックサムを確かめずにインストールします"
		}
		# -ne は大文字と小文字を区別しない
		if ($sum -and (Get-FileHash -Algorithm SHA256 -LiteralPath $installer).Hash -ne $sum) {
			throw "$name のチェックサムが合いません"
		}

		Write-Host "インストールしています..."
		# /S で画面を出さずに入れる。管理者の権限は要らない
		$process = Start-Process -FilePath $installer -ArgumentList '/S' -Wait -PassThru
		if ($process.ExitCode -ne 0) {
			throw "インストーラーが失敗しました（終了コード $($process.ExitCode)）"
		}
	} finally {
		Remove-Item -LiteralPath $tmp -Recurse -Force -ErrorAction SilentlyContinue
	}

	Write-Host "$(Join-Path $env:LOCALAPPDATA 'Programs\hidume') にインストールしました。スタートメニューから hidume を開いてください"
}

Install-Hidume
