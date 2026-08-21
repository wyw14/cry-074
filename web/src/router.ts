import { createRouter, createWebHistory } from 'vue-router'
import DashboardPage from './pages/dashboard-page'
import CampaignLibraryPage from './pages/campaign-library-page'
import ContentEditorPage from './pages/content-editor-page'
import PreviewPage from './pages/preview-page'
import ReviewQueuePage from './pages/review-queue-page'
import ExportCenterPage from './pages/export-center-page'
import AssetImpactPage from './pages/asset-impact-page'
import HistoryPage from './pages/history-page'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'dashboard', component: DashboardPage },
    { path: '/campaigns', name: 'campaigns', component: CampaignLibraryPage },
    { path: '/campaigns/:id/editor', name: 'editor', component: ContentEditorPage },
    { path: '/campaigns/:id/preview', name: 'preview', component: PreviewPage },
    { path: '/reviews', name: 'reviews', component: ReviewQueuePage },
    { path: '/exports', name: 'exports', component: ExportCenterPage },
    { path: '/assets', name: 'assets', component: AssetImpactPage },
    { path: '/campaigns/:id/history', name: 'history', component: HistoryPage },
  ],
})

export default router
