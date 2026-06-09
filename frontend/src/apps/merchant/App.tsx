import { Store, Package, DollarSign, Users, TrendingUp, Settings } from 'lucide-react'

export default function MerchantApp() {
  return (
    <div className="min-h-screen bg-gradient-to-br from-purple-50 via-white to-pink-50">
      {/* Header */}
      <header className="bg-white border-b border-gray-200 sticky top-0 z-50 shadow-sm">
        <div className="max-w-7xl mx-auto px-4 py-4">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 bg-gradient-to-br from-purple-500 to-pink-500 rounded-lg flex items-center justify-center">
                <Store className="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 className="text-xl font-bold text-gray-900">小红书 AI 电商 - 商家端</h1>
                <p className="text-xs text-gray-500">智能运营管理平台</p>
              </div>
            </div>
            <button className="flex items-center gap-2 bg-purple-500 text-white px-4 py-2 rounded-lg hover:bg-purple-600 transition">
              <Settings className="w-4 h-4" />
              <span>设置</span>
            </button>
          </div>
        </div>
      </header>

      <main className="max-w-7xl mx-auto px-4 py-8">
        {/* Stats Overview */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
          {[
            { icon: Package, label: '商品总数', value: '156', change: '+12', color: 'purple' },
            { icon: DollarSign, label: '本月营收', value: '¥45.2K', change: '+23%', color: 'green' },
            { icon: TrendingUp, label: '总销量', value: '3,248', change: '+18%', color: 'blue' },
            { icon: Users, label: '访客数', value: '28.5K', change: '+8%', color: 'orange' },
          ].map((stat, idx) => (
            <div
              key={idx}
              className="bg-white rounded-xl shadow-md p-6 border-2 border-gray-100 hover:shadow-lg transition"
            >
              <div className={`inline-flex p-3 rounded-lg bg-${stat.color}-50 mb-4`}>
                <stat.icon className={`w-6 h-6 text-${stat.color}-500`} />
              </div>
              <p className="text-sm text-gray-600 mb-1">{stat.label}</p>
              <div className="flex items-end justify-between">
                <p className="text-2xl font-bold text-gray-900">{stat.value}</p>
                <span className="text-sm font-semibold text-green-600">{stat.change}</span>
              </div>
            </div>
          ))}
        </div>

        {/* Main Dashboard */}
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          {/* Products Management */}
          <div className="lg:col-span-2 bg-white rounded-xl shadow-lg p-6 border-2 border-gray-100">
            <div className="flex items-center justify-between mb-6">
              <h2 className="text-xl font-bold text-gray-900 flex items-center gap-2">
                <Package className="w-5 h-5 text-purple-500" />
                商品管理
              </h2>
              <button className="bg-purple-500 text-white px-4 py-2 rounded-lg hover:bg-purple-600 transition text-sm font-semibold">
                + 添加商品
              </button>
            </div>
            <div className="space-y-3">
              {[
                { name: '夏季防晒衣', stock: 100, sales: 520, status: 'active' },
                { name: '玻尿酸保湿面霜', stock: 50, sales: 380, status: 'active' },
                { name: '有机绿茶', stock: 200, sales: 1200, status: 'active' },
                { name: 'AI智能手表', stock: 5, sales: 256, status: 'low_stock' },
              ].map((product, idx) => (
                <div
                  key={idx}
                  className="flex items-center justify-between p-4 bg-gradient-to-r from-gray-50 to-white rounded-lg border border-gray-200 hover:shadow-md transition"
                >
                  <div className="flex-1">
                    <h3 className="font-semibold text-gray-900 mb-1">{product.name}</h3>
                    <div className="flex items-center gap-4 text-sm text-gray-600">
                      <span>库存: {product.stock}</span>
                      <span>销量: {product.sales}</span>
                    </div>
                  </div>
                  <div className="flex items-center gap-2">
                    <span
                      className={`px-3 py-1 rounded-full text-xs font-semibold ${
                        product.status === 'active'
                          ? 'bg-green-100 text-green-700'
                          : 'bg-yellow-100 text-yellow-700'
                      }`}
                    >
                      {product.status === 'active' ? '在售' : '库存不足'}
                    </span>
                    <button className="text-purple-500 hover:text-purple-700 font-medium text-sm">
                      编辑
                    </button>
                  </div>
                </div>
              ))}
            </div>
          </div>

          {/* AI Insights */}
          <div className="space-y-6">
            {/* AI Optimization */}
            <div className="bg-white rounded-xl shadow-lg p-6 border-2 border-gray-100">
              <h2 className="text-lg font-bold text-gray-900 mb-4 flex items-center gap-2">
                <TrendingUp className="w-5 h-5 text-pink-500" />
                AI 优化建议
              </h2>
              <div className="space-y-3">
                {[
                  {
                    title: '商品描述优化',
                    desc: '「防晒衣」缺少关键词',
                    priority: 'high',
                  },
                  {
                    title: '定价策略',
                    desc: '「面霜」建议降价5%',
                    priority: 'medium',
                  },
                  {
                    title: '库存预警',
                    desc: '「智能手表」需要补货',
                    priority: 'high',
                  },
                ].map((insight, idx) => (
                  <div
                    key={idx}
                    className={`p-3 rounded-lg border-2 ${
                      insight.priority === 'high'
                        ? 'bg-red-50 border-red-200'
                        : 'bg-yellow-50 border-yellow-200'
                    }`}
                  >
                    <h4 className="font-semibold text-gray-900 text-sm mb-1">
                      {insight.title}
                    </h4>
                    <p className="text-xs text-gray-600">{insight.desc}</p>
                  </div>
                ))}
              </div>
            </div>

            {/* Quick Actions */}
            <div className="bg-gradient-to-br from-purple-500 to-pink-500 rounded-xl shadow-lg p-6 text-white">
              <h3 className="font-bold text-lg mb-4">快速操作</h3>
              <div className="space-y-2">
                {['查看订单', '库存管理', '数据报表', '客服消息'].map((action, idx) => (
                  <button
                    key={idx}
                    className="w-full text-left px-4 py-3 bg-white bg-opacity-20 hover:bg-opacity-30 rounded-lg transition backdrop-blur-sm font-medium"
                  >
                    {action}
                  </button>
                ))}
              </div>
            </div>
          </div>
        </div>

        {/* Feature Info */}
        <div className="mt-8 bg-gradient-to-r from-purple-500 to-pink-500 rounded-xl p-8 text-white shadow-2xl">
          <h2 className="text-2xl font-bold mb-4">商家端功能</h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div>
              <h3 className="font-bold mb-2">✍️ 详情优化</h3>
              <p className="text-sm opacity-90">AI 分析商品描述，给出 SEO 优化建议</p>
            </div>
            <div>
              <h3 className="font-bold mb-2">📦 智能管理</h3>
              <p className="text-sm opacity-90">库存预警、订单处理、自动客服</p>
            </div>
            <div>
              <h3 className="font-bold mb-2">📉 数据分析</h3>
              <p className="text-sm opacity-90">销售趋势、用户反馈摘要、定价策略</p>
            </div>
          </div>
        </div>
      </main>
    </div>
  )
}
