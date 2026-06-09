// Mock data for frontend demo

export interface Product {
  id: number;
  name: string;
  description: string;
  category: string;
  price: number;
  origPrice?: number;
  stock: number;
  sales: number;
  rating: number;
  imageUrl: string;
  tags: string[];
}

export const mockProducts: Product[] = [
  {
    id: 1,
    name: '夏季防晒衣',
    description: '轻薄透气，UPF50+防晒，多色可选。采用冰丝面料，穿着凉爽舒适，适合户外运动和日常通勤。',
    category: '服饰',
    price: 99.0,
    origPrice: 159.0,
    stock: 100,
    sales: 520,
    rating: 4.8,
    imageUrl: 'https://images.unsplash.com/photo-1556906781-9a412961c28c?w=400',
    tags: ['防晒', '夏季', '轻薄', '透气'],
  },
  {
    id: 2,
    name: '玻尿酸保湿面霜',
    description: '深层补水，适合干性肌肤。含5%高浓度玻尿酸，24小时持久保湿，改善肌肤干燥。',
    category: '美妆',
    price: 168.0,
    origPrice: 238.0,
    stock: 50,
    sales: 380,
    rating: 4.9,
    imageUrl: 'https://images.unsplash.com/photo-1556228578-dd526f1f964f?w=400',
    tags: ['保湿', '补水', '面霜', '玻尿酸'],
  },
  {
    id: 3,
    name: '有机绿茶',
    description: '高山有机茶叶，清香回甘。来自海拔1200米茶园，无农药残留，通过有机认证。',
    category: '食品',
    price: 58.0,
    origPrice: 88.0,
    stock: 200,
    sales: 1200,
    rating: 4.7,
    imageUrl: 'https://images.unsplash.com/photo-1564890369478-c89ca6d9cde9?w=400',
    tags: ['有机', '绿茶', '健康', '清香'],
  },
  {
    id: 4,
    name: 'AI智能手表',
    description: '健康监测+运动追踪，7天续航。支持心率、血氧、睡眠监测，50+运动模式。',
    category: '数码',
    price: 399.0,
    origPrice: 599.0,
    stock: 80,
    sales: 256,
    rating: 4.6,
    imageUrl: 'https://images.unsplash.com/photo-1579586337278-3befd40fd17a?w=400',
    tags: ['智能', '健康', '运动', '手表'],
  },
  {
    id: 5,
    name: '真丝睡衣套装',
    description: '100%桑蚕丝，亲肤透气。19姆米真丝面料，柔软顺滑，高端品质。',
    category: '服饰',
    price: 288.0,
    origPrice: 488.0,
    stock: 35,
    sales: 142,
    rating: 4.9,
    imageUrl: 'https://images.unsplash.com/photo-1596522354195-e84ae3c98731?w=400',
    tags: ['真丝', '睡衣', '舒适', '高端'],
  },
  {
    id: 6,
    name: '维生素C精华液',
    description: '美白淡斑，提亮肤色。20%高浓度VC，配合烟酰胺，有效改善暗沉。',
    category: '美妆',
    price: 198.0,
    origPrice: 298.0,
    stock: 120,
    sales: 890,
    rating: 4.8,
    imageUrl: 'https://images.unsplash.com/photo-1620916566398-39f1143ab7be?w=400',
    tags: ['美白', 'VC', '精华', '提亮'],
  },
];

export const mockCategories = [
  { name: '美妆', count: 1280, icon: '💄' },
  { name: '服饰', count: 2150, icon: '👔' },
  { name: '食品', count: 890, icon: '🍎' },
  { name: '数码', count: 560, icon: '📱' },
  { name: '家居', count: 720, icon: '🏠' },
];

export const mockTrendingKeywords = [
  '防晒',
  '夏季',
  '保湿',
  '有机',
  '智能',
  '真丝',
  '美白',
  '轻薄',
];

export function getProductById(id: number): Product | undefined {
  return mockProducts.find((p) => p.id === id);
}

export function getProductsByCategory(category: string): Product[] {
  return mockProducts.filter((p) => p.category === category);
}

export function searchProducts(keyword: string): Product[] {
  const lowerKeyword = keyword.toLowerCase();
  return mockProducts.filter(
    (p) =>
      p.name.toLowerCase().includes(lowerKeyword) ||
      p.description.toLowerCase().includes(lowerKeyword) ||
      p.tags.some((tag) => tag.includes(keyword))
  );
}
