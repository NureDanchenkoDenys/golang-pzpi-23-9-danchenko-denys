function Read-BookstoreSecret([string]$Prompt) {
    $secret = Read-Host $Prompt -AsSecureString
    return [System.Net.NetworkCredential]::new('', $secret).Password
}

$env:HTTP_ADDR = '127.0.0.1:8182'
$env:PUBLIC_BASE_URL = 'http://127.0.0.1:8182'
$env:DB_ADDR = '127.0.0.1:3306'
$env:DB_NAME = 'bookstore_lab4'
do {
    $env:DB_USER = (Read-Host 'MySQL username (see Username in your Workbench connection)').Trim()
    if (-not $env:DB_USER) {
        Write-Host 'Enter the MySQL account name to continue.'
    }
} until ($env:DB_USER)
$env:DB_PASSWORD = Read-BookstoreSecret 'MySQL password'
$env:ADMIN_USER = Read-Host 'Bookstore admin username'
$env:ADMIN_PASSWORD = Read-BookstoreSecret 'Bookstore admin password'
$env:LIQPAY_PUBLIC_KEY = Read-Host 'LiqPay sandbox public key (Enter to skip)'
$env:LIQPAY_PRIVATE_KEY = Read-BookstoreSecret 'LiqPay sandbox private key (Enter to skip)'
Remove-Item Function:\Read-BookstoreSecret
