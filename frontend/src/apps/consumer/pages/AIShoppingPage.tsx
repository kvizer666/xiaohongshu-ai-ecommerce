import { useState } from 'react'
import { Upload, MessageCircle, Sparkles, Send, Image as ImageIcon } from 'lucide-react'

export default function AIShoppingPage() {
  const [messages, setMessages] = useState<Array<{ role: string; content: string }>>([
    {
      role: 'assistant',
      content: '你好！我是AI购物助手，可以帮你：\n\n1. 📸 识别图片中的商品\n2. 💬 根据描述推荐商品\n3. 🔍 对比商品优劣\n4. 💡 提供购物建议\n\n请告诉我你想买什么？',
    },
  ])
  const [input, setInput] = useState('')

  const handleSend = () => {
    if (!input.trim()) return
    setMessages([...messages, { role: 'user', content: input }])
    setInput('')

    // Simulate AI response
    setTimeout(() => {
      setMessages((prev) => [
        ...prev,
        {
          role: 'assistant',
          content: `根据您的描述「${input}」，我为您推荐以下商品：\n\n✨ 推荐1：夏季防晒衣\n价格：¥99.00\n特点：轻薄透气、UPF50+防晒\n\n✨ 推荐2：玻尿酸保湿面霜\n价格：¥168.00\n特点：深层补水、适合干性肌肤\n\n需要查看详细信息吗？`,
        },
      ])
    }, 1000)
  }

  return (
    <div className="max-w-6xl mx-auto">
      {/* Header */}
      <div className="bg-gradient-to-r from-red-500 to-pink-500 rounded-2xl p-8 mb-8 text-white shadow-2xl">
        <div className="flex items-center gap-3 mb-3">
          <Sparkles className="w-10 h-10" />
          <h2 className="text-3xl font-bold">AI 智能购物助手</h2>
        </div>
        <p className="text-lg opacity-95">
          使用 GPT-4 Vision 和自然语言处理技术，为您提供最智能的购物体验
        </p>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
        {/* Image Upload */}
        <div className="bg-white rounded-xl shadow-lg p-6 border-2 border-gray-100 hover:border-red-200 transition">
          <h3 className="font-bold text-gray-900 mb-4 flex items-center gap-2 text-lg">
            <ImageIcon className="w-5 h-5 text-red-500" />
            上传图片识别
          </h3>
          <div className="border-3 border-dashed border-gray-300 rounded-xl p-12 text-center hover:border-red-400 hover:bg-red-50 transition-all cursor-pointer group">
            <Upload className="w-16 h-16 mx-auto mb-4 text-gray-400 group-hover:text-red-500 group-hover:scale-110 transition-all" />
            <p className="text-gray-600 font-medium mb-2">点击或拖拽图片到此处</p>
            <p className="text-sm text-gray-400">支持 JPG、PNG、WebP 格式，最大 10MB</p>
          </div>
          <div className="mt-4 p-4 bg-blue-50 rounded-lg border border-blue-200">
            <p className="text-sm text-blue-800">
              <strong>💡 提示：</strong> AI 可以识别图片中的商品类型、颜色、风格等特征，并为您推荐相似商品
            </p>
          </div>
        </div>

        {/* Quick Actions */}
        <div className="bg-white rounded-xl shadow-lg p-6 border-2 border-gray-100">
          <h3 className="font-bold text-gray-900 mb-4 flex items-center gap-2 text-lg">
            <Sparkles className="w-5 h-5 text-red-500" />
            快速提问
          </h3>
          <div className="space-y-3">
            {[
              '推荐适合油皮的面霜',
              '想买一件夏季防晒衣',
              '有什么好喝的有机茶？',
              '对比这两款智能手表',
            ].map((question, idx) => (
              <button
                key={idx}
                onClick={() => setInput(question)}
                className="w-full text-left px-4 py-3 bg-gradient-to-r from-gray-50 to-gray-100 hover:from-red-50 hover:to-pink-50 text-gray-700 hover:text-red-600 rounded-lg transition-all border border-gray-200 hover:border-red-300 hover:shadow-md font-medium"
              >
                💬 {question}
              </button>
            ))}
          </div>
          <div className="mt-6 p-4 bg-green-50 rounded-lg border border-green-200">
            <p className="text-sm text-green-800">
              <strong>🎯 使用技巧：</strong> 描述得越详细，AI 推荐越精准！可以说明肤质、预算、用途等信息
            </p>
          </div>
        </div>
      </div>

      {/* Chat Interface */}
      <div className="bg-white rounded-xl shadow-lg overflow-hidden border-2 border-gray-100">
        <div className="bg-gradient-to-r from-gray-50 to-gray-100 px-6 py-4 border-b border-gray-200">
          <h3 className="font-bold text-gray-900 flex items-center gap-2 text-lg">
            <MessageCircle className="w-5 h-5 text-red-500" />
            对话记录
          </h3>
        </div>

        {/* Messages */}
        <div className="h-96 overflow-y-auto p-6 space-y-4 bg-gradient-to-b from-gray-50 to-white">
          {messages.map((msg, idx) => (
            <div
              key={idx}
              className={`flex ${msg.role === 'user' ? 'justify-end' : 'justify-start'} animate-fade-in`}
            >
              <div
                className={`max-w-md px-5 py-3 rounded-2xl shadow-md ${
                  msg.role === 'user'
                    ? 'bg-gradient-to-r from-red-500 to-pink-500 text-white rounded-tr-none'
                    : 'bg-white text-gray-800 border-2 border-gray-100 rounded-tl-none'
                }`}
              >
                {msg.role === 'assistant' && (
                  <div className="flex items-center gap-2 mb-2 text-red-500 font-semibold">
                    <Sparkles className="w-4 h-4" />
                    <span>AI 助手</span>
                  </div>
                )}
                <div className="whitespace-pre-line leading-relaxed">{msg.content}</div>
              </div>
            </div>
          ))}
        </div>

        {/* Input - 修复布局 */}
        <div className="p-6 bg-gray-50 border-t-2 border-gray-100">
          <div className="flex gap-3">
            <input
              type="text"
              placeholder="输入你的问题，例如：推荐适合夏天的防晒产品..."
              className="flex-1 px-5 py-3 text-gray-900 bg-white border-2 border-gray-200 rounded-xl focus:outline-none focus:ring-2 focus:ring-red-500 focus:border-transparent transition"
              value={input}
              onChange={(e) => setInput(e.target.value)}
              onKeyPress={(e) => e.key === 'Enter' && handleSend()}
            />
            <button
              onClick={handleSend}
              disabled={!input.trim()}
              className="flex-shrink-0 bg-gradient-to-r from-red-500 to-pink-500 text-white px-8 py-3 rounded-xl hover:from-red-600 hover:to-pink-600 transition-all disabled:opacity-50 disabled:cursor-not-allowed font-semibold shadow-lg hover:shadow-xl flex items-center gap-2"
            >
              <Send className="w-5 h-5" />
              发送
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}
