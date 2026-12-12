# 最新リリースの hidume を Windows にインストールする（%LOCALAPPDATA%\Programs\hidume に入る）
#   powershell -c "irm https://raw.githubusercontent.com/noi/hidume/main/install.ps1 | iex"
# HIDUME_VERSION にタグ（v1.2.3-rc.1 など）を入れると、そのリリースを入れる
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

	$api = "https://api.github.com/repos/$repo/releases/latest"
	if ($env:HIDUME_VERSION) {
		$api = "https://api.github.com/repos/$repo/releases/tags/$env:HIDUME_VERSION"
	}
	$release = Invoke-RestMethod -UseBasicParsing -Uri $api
	$tag = $release.tag_name
	$name = "hidume-$tag-windows-amd64-installer.exe"
	$asset = $release.assets | Where-Object { $_.name -eq $name } | Select-Object -First 1
	if (-not $asset) {
		throw "$tag のリリースに Windows 版（$name）がありません"
	}

	$tmp = Join-Path ([IO.Path]::GetTempPath()) ("hidume-install-" + [Guid]::NewGuid())
	New-Item -ItemType Directory -Path $tmp | Out-Null
	try {
		$installer = Join-Path $tmp $name
		Write-Host "hidume $tag をダウンロードしています..."
		Invoke-WebRequest -UseBasicParsing -Uri $asset.browser_download_url -OutFile $installer

		# GitHub が出すチェックサム（sha256:<16 進>）と合うか確かめる。-ne は大文字と小文字を区別しない
		$sum = "$($asset.digest)" -replace '^sha256:', ''
		if (-not $sum -or (Get-FileHash -Algorithm SHA256 -LiteralPath $installer).Hash -ne $sum) {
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
