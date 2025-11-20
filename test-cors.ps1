# Test CORS preflight (OPTIONS request)
Write-Host "Testing CORS preflight (OPTIONS request)..." -ForegroundColor Green
$response = Invoke-WebRequest -Method OPTIONS `
    -Uri 'http://localhost:9000/api/v1/auth/login' `
    -Headers @{
        'Origin' = 'http://localhost:3000'
        'Access-Control-Request-Method' = 'POST'
        'Access-Control-Request-Headers' = 'content-type'
    } -UseBasicParsing

Write-Host "`nStatus Code: $($response.StatusCode)" -ForegroundColor Cyan
Write-Host "Headers:" -ForegroundColor Cyan
$response.Headers | Format-Table -AutoSize

Write-Host "`n================================`n" -ForegroundColor Yellow

# Test actual POST request
Write-Host "Testing actual POST request..." -ForegroundColor Green
try {
    $body = @{
        email = "test@example.com"
        password = "test123"
    } | ConvertTo-Json

    $response = Invoke-WebRequest -Method POST `
        -Uri 'http://localhost:9000/api/v1/auth/login' `
        -Headers @{
            'Origin' = 'http://localhost:3000'
            'Content-Type' = 'application/json'
        } `
        -Body $body -UseBasicParsing

    Write-Host "`nStatus Code: $($response.StatusCode)" -ForegroundColor Cyan
    Write-Host "CORS Headers:" -ForegroundColor Cyan
    $response.Headers.GetEnumerator() | Where-Object { $_.Key -like '*Access-Control*' } | Format-Table -AutoSize
    Write-Host "`nResponse:" -ForegroundColor Cyan
    $response.Content
} catch {
    Write-Host "Error: $_" -ForegroundColor Red
    Write-Host "Status: $($_.Exception.Response.StatusCode.value__)" -ForegroundColor Red
}

