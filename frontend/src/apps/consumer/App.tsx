import { Routes, Route } from 'react-router-dom'
import { Home, Sparkles, ShoppingCart, User } from 'lucide-react'
import HomePage from './pages/HomePage'
import ProductPage from './pages/ProductPage'
import AIShoppingPage from './pages/AIShoppingPage'

export default function ConsumerApp() {
  return (
    <div className="min-h-screen bg-gradient-to-br from-red-50 via-white to-pink-50">
      {/* Header */}
      <header className="bg-white border-b border-gray-200 sticky top-0 z-50 shadow-sm">
        <div className="max-w-7xl mx-auto px-4 py-4">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 bg-gradient-to-br from-red-500 to-pink-500 rounded-lg flex items-center justify-center">
                <Sparkles className="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 className="text-xl font-bold text-gray-900">小红书 AI 电商</h1>
                <p className="text-xs text-gray-500">AI 驱动的智能购物平台</p>
              </div>
            </div>

            <nav className="hidden md:flex items-center gap-6">
              <a href="/consumer" className="flex items-center gap-2 text-gray-700 hover:text-red-500 transition">
                <Home className="w-4 h-4" />
                <span>首页</span>
              </a>
              <a href="/consumer/ai-shopping" className="flex items-center gap-2 text-gray-700 hover:text-red-500 transition">
                <Sparkles className="w-4 h-4" />
                <span>AI 购物</span>
              </a>
              <a href="#" className="flex items-center gap-2 text-gray-700 hover:text-red-500 transition">
                <ShoppingCart className="w-4 h-4" />
                <span>购物车</span>
              </a>
              <a href="#" className="flex items-center gap-2 text-gray-700 hover:text-red-500 transition">
                <User className="w-4 h-4" />
                <span>我的</span>
              </a>
            </nav>
          </div>
        </div>
      </header>

      {/* Main Content */}
      <main className="max-w-7xl mx-auto px-4 py-8 animate-fade-in">
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/product/:id" element={<ProductPage />} />
          <Route path="/ai-shopping" element={<AIShoppingPage />} />
        </Routes>
      </main>

      {/* Footer */}
      <footer className="bg-gray-900 text-white mt-20">
        <div className="max-w-7xl mx-auto px-4 py-12">
          <div className="grid grid-cols-1 md:grid-cols-4 gap-8">
            <div>
              <h3 className="font-bold text-lg mb-4">关于我们</h3>
              <p className="text-gray-400 text-sm">
                AI Native 全栈电商平台<br />
                使用最新AI技术打造智能购物体验
              </p>
            </div>
            <div>
              <h3 className="font-bold text-lg mb-4">快速链接</h3>
              <ul className="space-y-2 text-sm text-gray-400">
                <li><a href="#" className="hover:text-white transition">帮助中心</a></li>
                <li><a href="#" className="hover:text-white transition">退换货政策</a></li>
                <li><a href="#" className="hover:text-white transition">隐私政策</a></li>
              </ul>
            </div>
            <div>
              <h3 className="font-bold text-lg mb-4">技术栈</h3>
              <ul className="space-y-2 text-sm text-gray-400">
                <li>Go + Gin</li>
                <li>Python + FastAPI</li>
                <li>React + TypeScript</li>
                <li>OpenAI GPT-4</li>
              </ul>
            </div>
            <div>
              <h3 className="font-bold text-lg mb-4">开源项目</h3>
              <p className="text-gray-400 text-sm mb-3">
                本项目采用 MIT 许可证
              </p>
              <a
                href="https://github.com/yourusername/xiaohongshu-ai-ecommerce"
                className="inline-block bg-red-500 text-white px-4 py-2 rounded-lg text-sm hover:bg-red-600 transition"
              >
                GitHub
              </a>
            </div>
          </div>
          <div className="border-t border-gray-800 mt-8 pt-8 text-center text-sm text-gray-500">
            <p>© 2026 小红书 AI 电商平台. 使用 AI 辅助开发 🤖</p>
          </div>
        </div>
      </footer>
    </div>
  )
}
