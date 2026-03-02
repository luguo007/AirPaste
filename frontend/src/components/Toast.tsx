/**
 * Toast 组件
 * 全局通知提示
 */

import { useEffect } from 'react';
import { useStore } from '../store';
import './Toast.css';

const TOAST_DURATION = 3000; // 3秒后自动消失

export function Toast() {
    const notifications = useStore((s) => s.notifications);
    const removeNotification = useStore((s) => s.removeNotification);

    // 自动移除通知
    useEffect(() => {
        if (notifications.length === 0) return;

        const timers = notifications.map((n) => {
            return setTimeout(() => {
                removeNotification(n.id);
            }, TOAST_DURATION);
        });

        return () => {
            timers.forEach(clearTimeout);
        };
    }, [notifications, removeNotification]);

    if (notifications.length === 0) {
        return null;
    }

    return (
        <div className="toast-container">
            {notifications.map((notification) => (
                <div
                    key={notification.id}
                    className={`toast toast-${notification.type}`}
                >
                    <span className="toast-icon">
                        {notification.type === 'success' && '✅'}
                        {notification.type === 'error' && '❌'}
                        {notification.type === 'info' && 'ℹ️'}
                    </span>
                    <span className="toast-message">{notification.message}</span>
                    <button
                        className="toast-close"
                        onClick={() => removeNotification(notification.id)}
                    >
                        ✕
                    </button>
                </div>
            ))}
        </div>
    );
}
