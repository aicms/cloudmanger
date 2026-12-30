import { useEffect, useState, useCallback } from 'react'
import { Table, Input, Select, Button, Tag, Drawer, Descriptions, Card, Space, App, Tooltip, Empty } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { ReloadOutlined, SearchOutlined, UndoOutlined, DeleteOutlined } from '@ant-design/icons'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { domainApi } from '../api'
import type { Domain } from '../types'
import { ProviderTag, DomainStatusTag } from '../components/Tags'
import { daysUntil, formatTime, providerName } from '../utils/format'
import PageHeader from '../components/PageHeader'
import Toolbar from '../components/Toolbar'

// 后端存的是 'YYYY-MM-DD HH:mm:ss'，列表里只展示日期部分
const dateOnly = (d?: string) => (d ? d.slice(0, 10) : '-')

const EMPTY_FILTERS = { provider: '', keyword: '', status: '' }

export default function Domains() {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const { message, modal } = App.useApp()
  const [data, setData] = useState<Domain[]>([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(false)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const [filters, setFilters] = useState(EMPTY_FILTERS)
  const [detail, setDetail] = useState<Domain | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const res = await domainApi.list({ page, page_size: pageSize, ...filters })
      setData(res.list || [])
      setTotal(res.total)
    } finally {
      setLoading(false)
    }
  }, [page, pageSize, filters])

  useEffect(() => {
    load()
  }, [load])

  // 业务联动：从仪表盘带 status 进入时预填状态筛选
  useEffect(() => {
    const status = searchParams.get('status')
    if (status) {
      setFilters((f) => ({ ...f, status }))
      setPage(1)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  // 删除已到期域名的本地记录（不动云端）
  const doDelete = (record: Domain) => {
    modal.confirm({
      title: '删除到期记录',
      content: `将删除域名「${record.domain_name}」的本地记录（含其解析记录缓存），不影响云上域名；若云上仍存在该域名，下次同步会连同解析记录一起重新出现。`,
      okText: '删除',
      cancelText: '取消',
      okButtonProps: { danger: true },
      onOk: async () => {
        await domainApi.remove(record.id)
        message.success('已删除到期记录')
        if (detail?.id === record.id) setDetail(null)
        if (data.length === 1 && page > 1) {
          setPage(page - 1)
        } else {
          load()
        }
      },
    })
  }

  const columns: ColumnsType<Domain> = [
    {
      title: '域名',
      dataIndex: 'domain_name',
      render: (v: string, r) => (
        <a onClick={() => setDetail(r)}>
          <strong>{v}</strong>
        </a>
      ),
    },
    {
      title: '云厂商',
      dataIndex: 'provider',
      width: 100,
      render: (v: string) => <ProviderTag provider={v} />,
    },
    { title: '注册商', dataIndex: 'registrar', width: 110 },
    { title: '注册日期', dataIndex: 'registration_date', width: 120, render: dateOnly },
    {
      title: '到期日期',
      dataIndex: 'expiry_date',
      width: 210,
      render: (d: string) => {
        const days = daysUntil(d)
        const color = days < 0 ? 'red' : days <= 7 ? 'red' : days <= 30 ? 'orange' : undefined
        return (
          <span style={{ whiteSpace: 'nowrap' }}>
            <Tag color={color}>{dateOnly(d)}</Tag>
            <span style={{ fontSize: 12, color: '#8c8c8c', marginLeft: 4 }}>
              {days > 0 ? `剩 ${days} 天` : days < 0 ? `已过期 ${-days} 天` : '今日到期'}
            </span>
          </span>
        )
      },
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (s: string) => <DomainStatusTag status={s} />,
    },
    {
      title: '操作',
      key: 'action',
      width: 170,
      render: (_, r) => (
        <Space size={0}>
          <Button type="link" size="small" onClick={() => navigate(`/dns-records?domain=${encodeURIComponent(r.domain_name)}`)}>
            解析记录
          </Button>
          {r.expiry_date && daysUntil(r.expiry_date) < 0 && (
            <Tooltip title="删除到期记录">
              <Button type="link" size="small" danger icon={<DeleteOutlined />} onClick={() => doDelete(r)} />
            </Tooltip>
          )}
        </Space>
      ),
    },
  ]

  const hasFilters = Object.values(filters).some(Boolean)
  const resetFilters = () => {
    setFilters(EMPTY_FILTERS)
    setPage(1)
  }

  return (
    <div>
      <PageHeader title="域名管理" />

      <Card styles={{ body: { padding: 20 } }}>
        <Toolbar
          left={
            <>
              <Select
                placeholder="云厂商"
                allowClear
                style={{ width: 130 }}
                value={filters.provider || undefined}
                onChange={(v) => {
                  setFilters((f) => ({ ...f, provider: v || '' }))
                  setPage(1)
                }}
                options={[
                  { value: 'aliyun', label: '阿里云' },
                  { value: 'tencent', label: '腾讯云' },
                ]}
              />
              <Select
                placeholder="状态"
                allowClear
                style={{ width: 130 }}
                value={filters.status || undefined}
                onChange={(v) => {
                  setFilters((f) => ({ ...f, status: v || '' }))
                  setPage(1)
                }}
                options={[
                  { value: 'ok', label: '正常' },
                  { value: 'expiring', label: '即将到期' },
                  { value: 'expired', label: '已过期' },
                ]}
              />
              <Input
                placeholder="搜索域名"
                allowClear
                prefix={<SearchOutlined />}
                style={{ width: 220 }}
                value={filters.keyword}
                onChange={(e) => setFilters((f) => ({ ...f, keyword: e.target.value }))}
                onPressEnter={() => {
                  setPage(1)
                  load()
                }}
              />
              {hasFilters && (
                <Button type="link" icon={<UndoOutlined />} onClick={resetFilters}>
                  重置
                </Button>
              )}
            </>
          }
          right={
            <Button icon={<ReloadOutlined />} onClick={load} loading={loading}>
              刷新
            </Button>
          }
        />

        <Table
          rowKey="id"
          loading={loading}
          columns={columns}
          dataSource={data}
          rowClassName={(r) => (r.expiry_date && daysUntil(r.expiry_date) < 0 ? 'cm-expired-row' : '')}
          size="middle"
          scroll={{ x: 900 }}
          locale={{
            emptyText: hasFilters ? (
              <Empty description="没有符合筛选条件的域名">
                <Button icon={<UndoOutlined />} onClick={resetFilters}>
                  清除筛选
                </Button>
              </Empty>
            ) : (
              <Empty description="暂无域名">
                <span style={{ color: '#8c8c8c', fontSize: 13 }}>请先在「云账号」中同步资源</span>
              </Empty>
            ),
          }}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: true,
            showTotal: (t) => `共 ${t} 个域名`,
            onChange: (p, ps) => {
              setPage(p)
              setPageSize(ps)
            },
          }}
        />
      </Card>

      <Drawer
        title={detail?.domain_name}
        open={!!detail}
        onClose={() => setDetail(null)}
        width={480}
        extra={
          detail && (
            <Space size={0}>
              {detail.expiry_date && daysUntil(detail.expiry_date) < 0 && (
                <Button type="link" danger icon={<DeleteOutlined />} onClick={() => doDelete(detail)}>
                  删除到期记录
                </Button>
              )}
              <Button type="link" onClick={() => navigate(`/dns-records?domain=${encodeURIComponent(detail.domain_name)}`)}>
                管理解析记录
              </Button>
            </Space>
          )
        }
      >
        {detail && (
          <Descriptions column={1} bordered size="small">
            <Descriptions.Item label="域名">{detail.domain_name}</Descriptions.Item>
            <Descriptions.Item label="云厂商">{providerName(detail.provider)}</Descriptions.Item>
            <Descriptions.Item label="注册商">{detail.registrar}</Descriptions.Item>
            <Descriptions.Item label="注册日期">{dateOnly(detail.registration_date)}</Descriptions.Item>
            <Descriptions.Item label="到期日期">
              <Space>
                <span>{dateOnly(detail.expiry_date)}</span>
                <DomainStatusTag status={detail.status} />
                {detail.expiry_date && (
                  <span style={{ color: '#8c8c8c', fontSize: 12 }}>
                    {(() => {
                      const d = daysUntil(detail.expiry_date)
                      return d < 0 ? `已过期 ${-d} 天` : d === 0 ? '今日到期' : `剩 ${d} 天`
                    })()}
                  </span>
                )}
              </Space>
            </Descriptions.Item>
            <Descriptions.Item label="DNS 服务器">{detail.dns_servers || '-'}</Descriptions.Item>
            <Descriptions.Item label="同步时间">{formatTime(detail.synced_at)}</Descriptions.Item>
          </Descriptions>
        )}
      </Drawer>
    </div>
  )
}
