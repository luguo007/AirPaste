/**
 * TextInput 组件
 * 文本输入对话框
 */

import { useState } from 'react';
import { createTextItem } from '../services/itemService';
import './TextInput.css';

interface TextInputProps {
    onClose: () => void;
}

export function TextInput({ onClose }: TextInputProps) {
    const [content, setContent] = useState('');
    const [ttl, setTtl] = useState('48h');
    const [submitting, setSubmitting] = useState(false);

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!content.trim()) return;

        setSubmitting(true);
        const success = await createTextItem(content, ttl);
        setSubmitting(false);

        if (success) {
            onClose();
        }
    };

    return (
        <div className="text-input-overlay" onClick={onClose}>
            <div className="text-input-modal" onClick={(e) => e.stopPropagation()}>
                <div className="text-input-header">
                    <h3>粘贴文本</h3>
                    <button className="text-input-close" onClick={onClose}>✕</button>
                </div>

                <form onSubmit={handleSubmit}>
                    <textarea
                        className="text-input-textarea"
                        value={content}
                        onChange={(e) => setContent(e.target.value)}
                        placeholder="输入或粘贴文本内容..."
                        autoFocus
                        rows={8}
                    />

                    <div className="text-input-footer">
                        <div className="text-input-ttl">
                            <label>有效期：</label>
                            <select value={ttl} onChange={(e) => setTtl(e.target.value)}>
                                <option value="1h">1 小时</option>
                                <option value="6h">6 小时</option>
                                <option value="24h">24 小时</option>
                                <option value="48h">48 小时</option>
                                <option value="168h">7 天</option>
                            </select>
                        </div>

                        <div className="text-input-actions">
                            <button
                                type="button"
                                className="btn btn-secondary"
                                onClick={onClose}
                            >
                                取消
                            </button>
                            <button
                                type="submit"
                                className="btn btn-primary"
                                disabled={!content.trim() || submitting}
                            >
                                {submitting ? '提交中...' : '保存'}
                            </button>
                        </div>
                    </div>
                </form>
            </div>
        </div>
    );
}
