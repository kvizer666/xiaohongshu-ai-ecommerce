import { Link } from 'react-router-dom'
import { Search, Sparkles, TrendingUp, Star, ShoppingBag } from 'lucide-react'
import { mockProducts, mockCategories, mockTrendingKeywords } from '@/utils/mockData'

export default function HomePage() {
  return (
    <div className="space-y-8">
      {/* Hero AI Shopping Banner */}
      <div className="relative overflow-hidden bg-gradient-to-r from-red-500 via-pink-500 to-rose-500 rounded-2xl shadow-2xl">
        <div className="absolute inset-0 bg-black opacity-10"></div>
        <div className="absolute top-0 right-0 w-96 h-96 bg-white opacity-10 rounded-full -mr-48 -mt-48"></div>
        <div className="absolute bottom-0 left-0 w-72 h-72 bg-white opacity-10 rounded-full -ml-36 -mb-36"></div>

        <div className="relative z-10 p-12">
          <div className="flex items-center gap-3 mb-4">
            <div className="bg-white bg-opacity-20 p-3 rounded-xl backdrop-blur-sm">
              <Sparkles className="w-8 h-8 text-white" />
            </div>
            <h2 className="text-4xl font-bold text-white">AI 智能购物助手</h2>
          </div>
          <p className="text-xl text-white text-opacity-95 mb-8 max-w-2xl">
            上传图片或描述需求，AI 帮你找到最合适的商品
            <br />
            <span className="text-sm opacity-80">支持多模态识别 · 自然语言理解 · 个性化推荐</span>
          </p>
          <div className="flex gap-4">
            <Link
              to="/consumer/ai-shopping"
              className="inline-flex items-center gap-2 bg-white text-red-500 px-8 py-4 rounded-xl font-semibold hover:bg-gray-100 transition shadow-lg hover:shadow-xl transform hover:-translate-y-0.5"
            >
              <Sparkles className="w-5 h-5" />
              立即体验
            </Link>
            <button className="inline-flex items-center gap-2 bg-white bg-opacity-20 text-white px-8 py-4 rounded-xl font-semibold hover:bg-opacity-30 transition backdrop-blur-sm">
              了解更多
            </button>
          </div>
        </div>
      </div>

      {/* Search Bar - 修复图标定位 */}
      <div className="bg-white rounded-xl shadow-md p-6">
        <div className="relative flex items-center">
          <Search className="absolute left-5 w-5 h-5 text-gray-400 pointer-events-none" />
          <input
            type="text"
            placeholder="搜索你想要的商品..."
            className="w-full px-6 py-4 pl-14 pr-24 text-gray-900 bg-gray-50 border-2 border-transparent rounded-xl focus:outline-none focus:ring-2 focus:ring-red-500 focus:border-transparent transition"
          />
          <button className="absolute right-2 bg-red-500 text-white px-6 py-2.5 rounded-lg hover:bg-red-600 transition font-medium">
            搜索
          </button>
        </div>
      </div>

      {/* Categories */}
      <div className="bg-white rounded-xl shadow-md p-6">
        <div className="flex items-center justify-between mb-6">
          <h3 className="text-2xl font-bold text-gray-900 flex items-center gap-2">
            <TrendingUp className="w-6 h-6 text-red-500" />
            热门分类
          </h3>
          <a href="#" className="text-red-500 hover:text-red-600 text-sm font-medium">
            查看全部 →
          </a>
        </div>
        <div className="grid grid-cols-2 md:grid-cols-5 gap-4">
          {mockCategories.map((cat, idx) => (
            <div
              key={cat.name}
              className="group bg-gradient-to-br from-gray-50 to-white rounded-xl p-6 text-center hover:shadow-lg hover:from-red-50 hover:to-pink-50 transition-all cursor-pointer border-2 border-transparent hover:border-red-200 transform hover:-translate-y-1"
              style={{ animationDelay: `${idx * 50}ms` }}
            >
              <div className="text-5xl mb-3 group-hover:scale-110 transition-transform">{cat.icon}</div>
              <div className="font-bold text-gray-900 mb-1">{cat.name}</div>
              <div className="text-xs text-gray-500">{cat.count.toLocaleString()} 件</div>
            </div>
          ))}
        </div>
      </div>

      {/* Trending Keywords */}
      <div className="bg-white rounded-xl shadow-md p-6">
        <h3 className="text-lg font-bold text-gray-900 mb-4 flex items-center gap-2">
          <Star className="w-5 h-5 text-yellow-500" />
          热搜词汇
        </h3>
        <div className="flex flex-wrap gap-2">
          {mockTrendingKeywords.map((keyword, idx) => (
            <span
              key={keyword}
              className="px-4 py-2 bg-gradient-to-r from-gray-50 to-gray-100 text-gray-700 rounded-full text-sm font-medium hover:from-red-50 hover:to-pink-50 hover:text-red-600 cursor-pointer transition-all border border-gray-200 hover:border-red-200 hover:shadow-md"
              style={{ animationDelay: `${idx * 30}ms` }}
            >
              {keyword}
            </span>
          ))}
        </div>
      </div>

      {/* Featured Products */}
      <div>
        <div className="flex items-center justify-between mb-6">
          <h3 className="text-2xl font-bold text-gray-900 flex items-center gap-2">
            <ShoppingBag className="w-6 h-6 text-red-500" />
            热门推荐
          </h3>
          <a href="#" className="text-red-500 hover:text-red-600 text-sm font-medium">
            更多商品 →
          </a>
        </div>
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
          {mockProducts.map((product, idx) => (
            <ProductCard key={product.id} product={product} index={idx} />
          ))}
        </div>
      </div>
    </div>
  )
}

function ProductCard({ product, index }: { product: any; index: number }) {
  return (
    <Link
      to={`/consumer/product/${product.id}`}
      className="group bg-white rounded-xl shadow-md hover:shadow-2xl transition-all overflow-hidden transform hover:-translate-y-2 animate-fade-in"
      style={{ animationDelay: `${index * 50}ms` }}
    >
      <div className="aspect-square bg-gradient-to-br from-gray-100 to-gray-200 overflow-hidden relative">
        <img
          src={product.imageUrl}
          alt={product.name}
          className="w-full h-full object-cover group-hover:scale-110 transition-transform duration-500"
        />
        {product.origPrice && (
          <div className="absolute top-3 right-3 bg-red-500 text-white px-3 py-1 rounded-full text-xs font-bold shadow-lg">
            -{Math.round(((product.origPrice - product.price) / product.origPrice) * 100)}%
          </div>
        )}
      </div>
      <div className="p-5">
        <div className="flex flex-wrap gap-1.5 mb-3">
          {product.tags.slice(0, 2).map((tag: string) => (
            <span key={tag} className="text-xs px-2.5 py-1 bg-red-50 text-red-600 rounded-full font-medium">
              {tag}
            </span>
          ))}
        </div>
        <h4 className="font-bold text-gray-900 mb-2 line-clamp-1 group-hover:text-red-500 transition">
          {product.name}
        </h4>
        <p className="text-sm text-gray-600 mb-4 line-clamp-2 leading-relaxed">
          {product.description}
        </p>
        <div className="flex items-baseline gap-2 mb-3">
          <span className="text-red-500 font-bold text-2xl">¥{product.price.toFixed(2)}</span>
          {product.origPrice && (
            <span className="text-sm text-gray-400 line-through">
              ¥{product.origPrice.toFixed(2)}
            </span>
          )}
        </div>
        <div className="flex items-center justify-between pt-3 border-t border-gray-100">
          <div className="flex items-center gap-1 text-yellow-500">
            <Star className="w-4 h-4 fill-current" />
            <span className="text-sm font-semibold text-gray-900">{product.rating}</span>
          </div>
          <span className="text-sm text-gray-500">已售 {product.sales.toLocaleString()}</span>
        </div>
      </div>
    </Link>
  )
}
