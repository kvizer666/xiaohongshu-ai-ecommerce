import { Routes, Route, Navigate } from 'react-router-dom'
import ConsumerApp from './apps/consumer/App'
import BuyerApp from './apps/buyer/App'
import MerchantApp from './apps/merchant/App'

function App() {
  return (
    <Routes>
      <Route path="/" element={<Navigate to="/consumer" replace />} />
      <Route path="/consumer/*" element={<ConsumerApp />} />
      <Route path="/buyer/*" element={<BuyerApp />} />
      <Route path="/merchant/*" element={<MerchantApp />} />
    </Routes>
  )
}

export default App
