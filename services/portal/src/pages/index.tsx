import { useState } from 'react'
import axios from 'axios'
import Head from 'next/head'

export default function Home() {
  const [gitUrl, setGitUrl] = useState('')
  const [branch, setBranch] = useState('main')
  const [environment, setEnvironment] = useState('dev')
  const [appName, setAppName] = useState('')
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState<any>(null)
  const [error, setError] = useState('')

  const handleDeploy = async (e: React.FormEvent) => {
    e.preventDefault()
    setLoading(true)
    setError('')
    setResult(null)

    try {
      const response = await axios.post(`${process.env.API_URL || 'http://localhost:3001'}/api/v1/deploy`, {
        gitUrl,
        branch,
        environment,
        appName: appName || undefined,
      })

      setResult(response.data)
    } catch (err: any) {
      setError(err.response?.data?.error || 'Deployment failed')
    } finally {
      setLoading(false)
    }
  }

  return (
    <>
      <Head>
        <title>IDP Portal - Deploy Your App</title>
        <meta name="description" content="Simple GitOps deployment portal" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
      </Head>
      <main className="min-h-screen flex items-center justify-center bg-gradient-to-br from-blue-50 to-indigo-100 p-4">
        <div className="max-w-2xl w-full">
          <div className="bg-white rounded-lg shadow-xl p-8">
            <h1 className="text-3xl font-bold text-gray-900 mb-2">
              🚀 IDP Portal
            </h1>
            <p className="text-gray-600 mb-8">
              Deploy your application from Git repository in seconds
            </p>

            <form onSubmit={handleDeploy} className="space-y-6">
              <div>
                <label htmlFor="gitUrl" className="block text-sm font-medium text-gray-700 mb-2">
                  Git Repository URL *
                </label>
                <input
                  type="url"
                  id="gitUrl"
                  value={gitUrl}
                  onChange={(e) => setGitUrl(e.target.value)}
                  placeholder="https://github.com/username/my-app"
                  required
                  className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-transparent"
                />
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label htmlFor="branch" className="block text-sm font-medium text-gray-700 mb-2">
                    Branch
                  </label>
                  <input
                    type="text"
                    id="branch"
                    value={branch}
                    onChange={(e) => setBranch(e.target.value)}
                    placeholder="main"
                    className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-transparent"
                  />
                </div>

                <div>
                  <label htmlFor="appName" className="block text-sm font-medium text-gray-700 mb-2">
                    App Name (optional)
                  </label>
                  <input
                    type="text"
                    id="appName"
                    value={appName}
                    onChange={(e) => setAppName(e.target.value)}
                    placeholder="Auto-detected"
                    className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-transparent"
                  />
                </div>
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  Environment
                </label>
                <div className="flex gap-4">
                  {['dev', 'staging', 'prod'].map((env) => (
                    <label key={env} className="flex items-center">
                      <input
                        type="radio"
                        name="environment"
                        value={env}
                        checked={environment === env}
                        onChange={(e) => setEnvironment(e.target.value)}
                        className="mr-2"
                      />
                      <span className="capitalize">{env}</span>
                    </label>
                  ))}
                </div>
              </div>

              <button
                type="submit"
                disabled={loading}
                className="w-full bg-indigo-600 text-white py-3 px-6 rounded-lg font-semibold hover:bg-indigo-700 disabled:bg-gray-400 disabled:cursor-not-allowed transition"
              >
                {loading ? 'Deploying...' : 'Deploy Application'}
              </button>
            </form>

            {error && (
              <div className="mt-6 p-4 bg-red-50 border border-red-200 rounded-lg">
                <p className="text-red-800 font-medium">Error</p>
                <p className="text-red-600 text-sm">{error}</p>
              </div>
            )}

            {result && (
              <div className="mt-6 p-4 bg-green-50 border border-green-200 rounded-lg">
                <p className="text-green-800 font-medium mb-2">✅ Deployment Created!</p>
                <div className="space-y-2 text-sm">
                  <p>
                    <span className="font-medium">App:</span> {result.appName}
                  </p>
                  <p>
                    <span className="font-medium">Environment:</span> {result.environment}
                  </p>
                  <p>
                    <span className="font-medium">URL:</span>{' '}
                    <a
                      href={result.url}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="text-indigo-600 hover:underline"
                    >
                      {result.url}
                    </a>
                  </p>
                  <p>
                    <span className="font-medium">ArgoCD:</span>{' '}
                    <a
                      href={result.argoCdUrl}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="text-indigo-600 hover:underline"
                    >
                      View in ArgoCD
                    </a>
                  </p>
                  <p className="text-gray-600 mt-2">
                    ArgoCD will automatically sync and deploy your application in ~30 seconds
                  </p>
                </div>
              </div>
            )}
          </div>

          <div className="mt-6 text-center text-sm text-gray-600">
            <p>
              View all deployments in{' '}
              <a href="/deployments" className="text-indigo-600 hover:underline">
                Deployments
              </a>
            </p>
          </div>
        </div>
      </main>
    </>
  )
}

