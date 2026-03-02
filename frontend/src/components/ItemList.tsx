/**
 * ItemList 组件
 * 显示条目列表
 */

import { useItems } from '../services/itemService';
import { ItemCard } from './ItemCard';
import './ItemList.css';

export function ItemList() {
    const { items, loading } = useItems();

    if (loading && items.length === 0) {
        return (
            <div className="item-list-empty">
                <div className="loading-spinner"></div>
                <p>加载中...</p>
            </div>
        );
    }

    if (items.length === 0) {
        return (
            <div className="item-list-empty">
                <div className="empty-icon">📭</div>
                <p>剪贴板为空</p>
                <p className="empty-hint">粘贴文本或上传文件开始使用</p>
            </div>
        );
    }

    return (
        <div className="item-list">
            {items.map((item) => (
                <ItemCard key={item.id} item={item} />
            ))}
        </div>
    );
}
