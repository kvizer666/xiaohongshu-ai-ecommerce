import { Link } from 'react-router-dom'
import { Search, ShoppingBag, Sparkles, TrendingUp } from 'lucide-react'
import { mockProducts, mockCategories, mockTrendingKeywords } from '@/utils/mockData'

export default function HomePage() {
  return (
    <div className="space-y-8">
      {/* AI Shopping Banner */}
      <div className="bg-gradient-to-r from-red-500 to-pink-500 rounded-lg p-8 text-white">
        <div className="flex items-center gap-3 mb-4">
          <Sparkles className="w-8 h-8" />
          <h2 className="text-3xl font-bold">AI 智能购物助手</h2>
        </div>
        <p className="text-lg mb-6">
          上传图片或描述需求，AI 帮你找到最合适的商品
        </p>
        <Link
          to="/consumer/ai-shopping"
          className="inline-block bg-white text-red-500 px-6 py-3 rounded-lg font-semibold hover:bg-gray-100 transition"
        >
          开始体验 AI 购物
        </Link>
      </div>

      {/* Search Bar */}
      <div className="relative">
        <input
          type="text"
          placeholder="搜索商品..."
          className="w-full px-4 py-3 pl-12 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-red-500"
        />
        <Search className="absolute left-4 top-3.5 w-5 h-5 text-gray-400" />
      </div>

      {/* Categories */}
      <div>
        <h3 className="text-xl font-bold mb-4 flex items-center gap-2">
          <TrendingUp className="w-5 h-5" />
          热门分类
        </h3>
        <div className="grid grid-cols-2 md:grid-cols-5 gap-4">
          {mockCategories.map((cat) => (
            <div
              key={cat.name}
              className="bg-white rounded-lg p-4 text-center hover:shadow-md transition cursor-pointer"
            >
              <div className="text-4xl mb-2">{cat.icon}</div>
              <div className="font-semibold">{cat.name}</div>
              <div className="text-sm text-gray-500">{cat.count} 件商品</div>
            </div>
          ))}
        </div>
      </div>

      {/* Trending Keywords */}
      <div>
        <h3 className="text-lg font-semibold mb-3">热搜词</h3>
        <div className="flex flex-wrap gap-2">
          {mockTrendingKeywords.map((keyword) => (
            <span
              key={keyword}
              className="px-3 py-1 bg-gray-100 rounded-full text-sm hover:bg-red-50 hover:text-red-500 cursor-pointer transition"
            >
              {keyword}
            </span>
          ))}
        </div>
      </div>

      {/* Featured Products */}
      <div>
        <h3 className="text-xl font-bold mb-4">热门推荐</h3>
        <div className="grid grid-cols-1 md:grid-cols-3 lg:grid-cols-4 gap-6">
          {mockProducts.map((product) => (
            <ProductCard key={product.id} product={product} />
          ))}
        </div>
      </div>
    </div>
  )
}

function ProductCard({ product }: { product: any }) {
  return (
    <Link
      to={`/consumer/product/${product.id}`}
      className="bg-white rounded-lg shadow-sm hover:shadow-md transition overflow-hidden"
    >
      <div className="aspect-square bg-gray-200 overflow-hidden">
        <img
          src={product.imageUrl}
          alt={product.name}
          className="w-full h-full object-cover hover:scale-105 transition-transform"
        />
      </div>
      <div className="p-4">
        <div className="flex flex-wrap gap-1 mb-2">
          {product.tags.slice(0, 2).map((tag: string) => (
            <span key={tag} className="text-xs px-2 py-0.5 bg-red-50 text-red-600 rounded">
              {tag}
            </span>
          ))}
        </div>
        <h4 className="font-semibold mb-2 line-clamp-1">{product.name}</h4>
        <p className="text-sm text-gray-600 mb-3 line-clamp-2">{product.description}</p>
        <div className="flex items-center justify-between">
          <div>
            <span className="text-red-500 font-bold text-lg">¥{product.price.toFixed(2)}</span>
            {product.origPrice && (
              <span className="text-sm text-gray-400 line-through ml-2">
                ¥{product.origPrice.toFixed(2)}
              </span>
            )}
          </div>
        </div>
        <div className="flex items-center justify-between mt-2 text-sm text-gray-500">
          <span>⭐ {product.rating}</span>
          <span>已售 {product.sales}</span>
        </div>
      </div>
    </Link>
  )
}
