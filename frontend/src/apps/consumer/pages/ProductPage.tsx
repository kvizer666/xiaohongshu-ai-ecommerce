import { useParams } from 'react-router-dom'

export default function ProductPage() {
  const { id } = useParams()

  return (
    <div className="bg-white rounded-lg shadow-sm p-6">
      <h2 className="text-2xl font-bold mb-4">商品详情 #{id}</h2>
      <p className="text-gray-600">商品详情页面开发中...</p>
    </div>
  )
}
