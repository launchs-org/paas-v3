// 画面の入口。URL と画面の対応を決める。

import '@fontsource-variable/roboto'
import '@fontsource-variable/inter'
import '@fontsource-variable/noto-sans-jp'
import '@fontsource-variable/jetbrains-mono'
import './globals.css'

import { MotionConfig } from 'motion/react'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { createBrowserRouter, Outlet, RouterProvider, ScrollRestoration } from 'react-router'

import { AppShell } from '@/components/launchs/app-shell'
import { MuiRoot } from '@/components/launchs/mui-root'
import { AuthForm } from '@/components/launchs/auth-form'
import { ThemeProvider } from '@/components/launchs/theme-provider'
import Account from '@/pages/account'
import CliLogin from '@/pages/cli-login'
import Add from '@/pages/add'
import AddImage from '@/pages/add-image'
import AddTemplate from '@/pages/add-template'
import Admin from '@/pages/admin'
import GithubBuild from '@/pages/github-build'
import GithubWizard from '@/pages/github-wizard'
import Jobs from '@/pages/jobs'
import Logs from '@/pages/logs'
import Metrics from '@/pages/metrics'
import { NotFound } from '@/pages/not-found'
import PipelineRun from '@/pages/pipeline-run'
import Pipelines from '@/pages/pipelines'
import Projects from '@/pages/projects'
import RoutesPage from '@/pages/routes'
import Services from '@/pages/services'
import Settings from '@/pages/settings'
import Specs from '@/pages/specs'
import Tokens from '@/pages/tokens'
import Topology from '@/pages/topology'
import Volumes from '@/pages/volumes'
import Workload from '@/pages/workload'
import Workloads from '@/pages/workloads'

const router = createBrowserRouter([
  {
    element: (
      <>
        <Outlet />
        <ScrollRestoration />
      </>
    ),
    children: [
      { path: '/login', element: <AuthForm mode="login" /> },
      { path: '/signup', element: <AuthForm mode="signup" /> },
      {
        element: (
          <AppShell>
            <Outlet />
          </AppShell>
        ),
        children: [
          { path: '/', element: <Projects /> },
          { path: '/account', element: <Account /> },
          { path: '/tokens', element: <Tokens /> },
          { path: '/cli-login', element: <CliLogin /> },
          { path: '/admin', element: <Admin /> },
          { path: '/projects/:id', element: <Topology /> },
          { path: '/projects/:id/workloads', element: <Workloads /> },
          { path: '/projects/:id/workloads/:wid', element: <Workload /> },
          { path: '/projects/:id/specs', element: <Specs /> },
          { path: '/projects/:id/volumes', element: <Volumes /> },
          { path: '/projects/:id/services', element: <Services /> },
          { path: '/projects/:id/routes', element: <RoutesPage /> },
          { path: '/projects/:id/jobs', element: <Jobs /> },
          { path: '/projects/:id/pipelines', element: <Pipelines /> },
          { path: '/projects/:id/pipelines/:pid', element: <PipelineRun /> },
          { path: '/projects/:id/pipelines/:pid/runs/:rid', element: <PipelineRun /> },
          { path: '/projects/:id/logs', element: <Logs /> },
          { path: '/projects/:id/metrics', element: <Metrics /> },
          { path: '/projects/:id/settings', element: <Settings /> },
          { path: '/projects/:id/add', element: <Add /> },
          { path: '/projects/:id/add/image', element: <AddImage /> },
          { path: '/projects/:id/add/template/:tid', element: <AddTemplate /> },
          { path: '/projects/:id/add/code', element: <GithubWizard /> },
          { path: '/projects/:id/add/code/:linkId', element: <GithubBuild /> },
          { path: '*', element: <NotFound /> },
        ],
      },
    ],
  },
])

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <ThemeProvider>
      {/* 動きを減らす設定の人には、位置と大きさの動きを止める */}
      <MotionConfig reducedMotion="user">
        <MuiRoot>
          <RouterProvider router={router} />
        </MuiRoot>
      </MotionConfig>
    </ThemeProvider>
  </StrictMode>,
)
