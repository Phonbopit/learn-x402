import { x402Client, wrapFetchWithPayment, x402HTTPClient } from '@x402/fetch'
import { registerExactEvmScheme } from '@x402/evm/exact/client'
import { privateKeyToAccount } from 'viem/accounts'

import 'dotenv/config'

const privateKey = process.env.PRIVATE_KEY as `0x${string}`

const baseURL = 'http://localhost:4900'
const endpointPath = '/crypto/price?symbol=bitcoin&vs=usd'

async function main(): Promise<void> {
  const url = new URL(endpointPath, baseURL).toString()
  const evmSigner = privateKeyToAccount(privateKey)

  const client = new x402Client()
  registerExactEvmScheme(client, { signer: evmSigner })

  const fetchWithPayment = wrapFetchWithPayment(fetch, client)

  console.log(`Making request to: ${url}\n`)
  const response = await fetchWithPayment(url, { method: 'GET' })
  const body = await response.json()
  console.log('Response body:', body)

  if (response.ok) {
    const paymentResponse = new x402HTTPClient(client).getPaymentSettleResponse((name) =>
      response.headers.get(name),
    )
    console.log('\nPayment response:', JSON.stringify(paymentResponse, null, 2))
  } else {
    console.log(`\nNo payment settled (response status: ${response.status})`)
  }
}

main().catch((error) => {
  console.error(error?.response?.data?.error ?? error)
  process.exit(1)
})
