import { TrendingUp, BarChart3, Users, Package } from 'lucide-react'

export default function BuyerApp() {
  return (
    <div className="min-h-screen bg-gradient-to-br from-blue-50 via-white to-indigo-50">
      {/* Header */}
      <header className="bg-white border-b border-gray-200 sticky top-0 z-50 shadow-sm">
        <div className="max-w-7xl mx-auto px-4 py-4">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 bg-gradient-to-br from-blue-500 to-indigo-500 rounded-lg flex items-center justify-center">
              <TrendingUp className="w-6 h-6 text-white" />
            </div>
            <div>
              <h1 className="text-xl font-bold text-gray-900">小红书 AI 电商 - 买手端</h1>
              <p className="text-xs text-gray-500">数据驱动的选品平台</p>
            </div>
          </div>
        </div>
      </header>

      <main className="max-w-7xl mx-auto px-4 py-8">
        {/* Stats Cards */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
          {[
            { icon: Package, label: '管理商品', value: '128', color: 'blue' },
            { icon: TrendingUp, label: '本月销量', value: '2,456', color: 'green' },
            { icon: Users, label: '粉丝数', value: '15.2K', color: 'purple' },
            { icon: BarChart3, label: '转化率', value: '12.8%', color: 'orange' },
          ].map((stat, idx) => (
            <div
              key={idx}
              className="bg-white rounded-xl shadow-md p-6 border-2 border-gray-100 hover:shadow-lg transition"
            >
              <div className={`inline-flex p-3 rounded-lg bg-${stat.color}-50 mb-4`}>
                <stat.icon className={`w-6 h-6 text-${stat.color}-500`} />
              </div>
              <p className="text-sm text-gray-600 mb-1">{stat.label}</p>
              <p className="text-2xl font-bold text-gray-900">{stat.value}</p>
            </div>
          ))}
        </div>

        {/* Main Content */}
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          {/* Trend Analysis */}
          <div className="bg-white rounded-xl shadow-lg p-6 border-2 border-gray-100">
            <h2 className="text-xl font-bold text-gray-900 mb-4 flex items-center gap-2">
              <TrendingUp className="w-5 h-5 text-blue-500" />
              趋势分析
            </h2>
            <div className="space-y-4">
              {[
                { keyword: '防晒', growth: '+25.3%', trend: 'up' },
                { keyword: '夏季服饰', growth: '+18.7%', trend: 'up' },
                { keyword: '有机食品', growth: '+12.4%', trend: 'up' },
                { keyword: '智能手表', growth: '-5.2%', trend: 'down' },
              ].map((item, idx) => (
                <div
                  key={idx}
                  className="flex items-center justify-between p-4 bg-gradient-to-r from-gray-50 to-white rounded-lg border border-gray-200"
                >
                  <span className="font-semibold text-gray-900">{item.keyword}</span>
                  <span
                    className={`font-bold ${
                      item.trend === 'up' ? 'text-green-600' : 'text-red-600'
                    }`}
                  >
                    {item.growth}
                  </span>
                </div>
              ))}
            </div>
          </div>

          {/* AI Recommendations */}
          <div className="bg-white rounded-xl shadow-lg p-6 border-2 border-gray-100">
            <h2 className="text-xl font-bold text-gray-900 mb-4 flex items-center gap-2">
              <Package className="w-5 h-5 text-indigo-500" />
              AI 选品建议
            </h2>
            <div className="space-y-4">
              {[
                {
                  name: '夏季防晒衣',
                  score: '9.2',
                  reason: '搜索量上升，竞争度适中',
                },
                {
                  name: '保湿面霜',
                  score: '8.8',
                  reason: '季节需求旺盛，复购率高',
                },
                {
                  name: '有机绿茶',
                  score: '8.5',
                  reason: '健康趋势增长，利润可观',
                },
              ].map((item, idx) => (
                <div
                  key={idx}
                  className="p-4 bg-gradient-to-r from-indigo-50 to-blue-50 rounded-lg border-2 border-indigo-200"
                >
                  <div className="flex items-center justify-between mb-2">
                    <h3 className="font-bold text-gray-900">{item.name}</h3>
                    <span className="bg-indigo-500 text-white px-3 py-1 rounded-full text-sm font-bold">
                      {item.score}
                    </span>
                  </div>
                  <p className="text-sm text-gray-600">{item.reason}</p>
                </div>
              ))}
            </div>
          </div>
        </div>

        {/* Feature Info */}
        <div className="mt-8 bg-gradient-to-r from-blue-500 to-indigo-500 rounded-xl p-8 text-white shadow-2xl">
          <h2 className="text-2xl font-bold mb-4">买手端功能</h2>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            <div>
              <h3 className="font-bold mb-2">📊 趋势洞察</h3>
              <p className="text-sm opacity-90">AI 分析热门内容标签和话题，预测爆款商品趋势</p>
            </div>
            <div>
              <h3 className="font-bold mb-2">🎯 智能选品</h3>
              <p className="text-sm opacity-90">根据用户画像推荐商品，自动生成推广文案</p>
            </div>
            <div>
              <h3 className="font-bold mb-2">📈 数据看板</h3>
              <p className="text-sm opacity-90">商品表现可视化，AI 生成周报和优化建议</p>
            </div>
          </div>
        </div>
      </main>
    </div>
  )
}
