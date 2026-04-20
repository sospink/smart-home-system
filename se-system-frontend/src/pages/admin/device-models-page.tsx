import {
  DrawerForm,
  ProCard,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
  ProTable,
  QueryFilter,
  StatisticCard,
} from "@ant-design/pro-components";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, Button, Empty, Popconfirm, Space, Tag, Typography, message } from "antd";
import { useMemo, useState } from "react";

import { HorizontalText } from "../../components/common/horizontal-text";
import { hasPermission } from "../../lib/permissions";
import { getRequestErrorDescription } from "../../lib/request";
import {
  createDeviceModel,
  deleteDeviceModel,
  listDeviceModels,
  updateDeviceModel,
} from "../../services/device-management";
import { useAuthStore } from "../../stores/auth-store";
import type { DeviceModelItem, DeviceModelPayload } from "../../types/api";

interface DeviceModelFilters {
  keyword: string;
  category: string;
}

interface DeviceModelPagination {
  current: number;
  pageSize: number;
}

const initialFilters: DeviceModelFilters = {
  keyword: "",
  category: "",
};

const categoryOptions = [
  { label: "智能照明", value: "light" },
  { label: "环境调节", value: "air_conditioner" },
  { label: "门禁控制", value: "access_control" },
  { label: "安防监控", value: "security" },
];

const categoryLabelMap = Object.fromEntries(
  categoryOptions.map((item) => [item.value, item.label]),
) as Record<string, string>;

// 合同第9条：设备模型管理页需支持属性、功能点、事件的模型定义与编辑。
export function DeviceModelsPage() {
  const queryClient = useQueryClient();
  const user = useAuthStore((state) => state.user);
  const canManageDevices = hasPermission(user, "device.manage");
  const [filters, setFilters] = useState(initialFilters);
  const [pagination, setPagination] = useState<DeviceModelPagination>({
    current: 1,
    pageSize: 8,
  });

  const modelsQuery = useQuery({
    queryKey: ["device-models", filters, pagination],
    queryFn: () =>
      listDeviceModels({
        page: pagination.current,
        pageSize: pagination.pageSize,
        keyword: filters.keyword,
        category: filters.category,
      }),
  });

  const createMutation = useMutation({
    mutationFn: (payload: DeviceModelPayload) => createDeviceModel(payload),
    onSuccess: () => {
      message.success("创建设备模型成功");
      void queryClient.invalidateQueries({ queryKey: ["device-models"] });
    },
    onError: (error) =>
      message.error(getRequestErrorDescription(error, "创建设备模型失败")),
  });

  const updateMutation = useMutation({
    mutationFn: ({
      modelId,
      payload,
    }: {
      modelId: number;
      payload: DeviceModelPayload;
    }) => updateDeviceModel(modelId, payload),
    onSuccess: () => {
      message.success("保存设备模型成功");
      void queryClient.invalidateQueries({ queryKey: ["device-models"] });
    },
    onError: (error) =>
      message.error(getRequestErrorDescription(error, "保存设备模型失败")),
  });

  const deleteMutation = useMutation({
    mutationFn: (modelId: number) => deleteDeviceModel(modelId),
    onSuccess: () => {
      message.success("删除设备模型成功");
      void queryClient.invalidateQueries({ queryKey: ["device-models"] });
    },
    onError: (error) =>
      message.error(getRequestErrorDescription(error, "删除设备模型失败")),
  });

  const totalProperties = useMemo(
    () =>
      (modelsQuery.data?.items ?? []).reduce(
        (total, item) => total + item.property_codes.length,
        0,
      ),
    [modelsQuery.data?.items],
  );

  return (
    <Space direction="vertical" size={16} style={{ width: "100%" }}>
      <div className="table-summary">
        <StatisticCard
          statistic={{
            title: "模型总数",
            value: modelsQuery.data?.total ?? 0,
            suffix: "个",
          }}
        />
        <StatisticCard
          statistic={{
            title: "属性总数",
            value: totalProperties,
            suffix: "项",
          }}
        />
        <StatisticCard
          statistic={{
            title: "绑定设备数",
            value:
              (modelsQuery.data?.items ?? []).reduce(
                (total, item) => total + item.bound_device_count,
                0,
              ) ?? 0,
            suffix: "台",
          }}
        />
        <StatisticCard
          statistic={{
            title: "覆盖分类",
            value: new Set((modelsQuery.data?.items ?? []).map((item) => item.category)).size,
            suffix: "类",
          }}
        />
      </div>

      <ProCard
        title="设备模型管理"
        extra={
          <Space size={8}>
            <Tag color="processing">模型配置</Tag>
            <Tag>{user?.workspace_name ?? "未选择工作空间"}</Tag>
          </Space>
        }
      >
        {modelsQuery.isError ? (
          <Alert
            showIcon
            type="error"
            message="设备模型加载失败"
            description={getRequestErrorDescription(modelsQuery.error, "当前工作空间下的设备模型暂时不可用。")}
            style={{ marginBottom: 12 }}
          />
        ) : null}
        <Typography.Text type="secondary">
          当前页面支持定义设备属性、功能点和事件模型，用于后续低代码工作台、实时监控与设备接入能力复用。
        </Typography.Text>
      </ProCard>

      <ProCard>
        <QueryFilter
          defaultCollapsed={false}
          submitter={{
            searchConfig: {
              submitText: "模型筛选",
              resetText: "重置条件",
            },
          }}
          onFinish={async (values) => {
            setFilters({
              keyword: values.keyword ?? "",
              category: values.category ?? "",
            });
            setPagination((current) => ({ ...current, current: 1 }));
            return true;
          }}
        >
          <ProFormText
            name="keyword"
            label="关键字"
            placeholder="模型名称 / 编码 / 说明"
          />
          <ProFormSelect
            name="category"
            label="设备分类"
            options={categoryOptions}
          />
        </QueryFilter>
      </ProCard>

      <ProTable<DeviceModelItem>
        rowKey="id"
        search={false}
        options={false}
        loading={modelsQuery.isLoading}
        headerTitle="设备模型定义"
        dataSource={modelsQuery.data?.items ?? []}
        scroll={{ x: "max-content", scrollToFirstRowOnChange: true }}
        toolBarRender={() => [
          <DrawerForm<DeviceModelPayload>
            key="create-model"
            title="新建设备模型"
            trigger={<Button type="primary" disabled={!canManageDevices}>新建设备模型</Button>}
            width={520}
            onFinish={async (values) => {
              await createMutation.mutateAsync(values);
              return true;
            }}
          >
            <ProFormText
              name="name"
              label="模型名称"
              rules={[{ required: true, message: "请输入模型名称" }]}
            />
            <ProFormText
              name="model_code"
              label="模型编码"
              rules={[{ required: true, message: "请输入模型编码" }]}
            />
            <ProFormSelect
              name="category"
              label="设备分类"
              rules={[{ required: true, message: "请选择设备分类" }]}
              options={categoryOptions}
            />
            <ProFormSelect
              name="property_codes"
              label="属性定义"
              fieldProps={{ mode: "tags", tokenSeparators: [","] }}
              placeholder="如 power,brightness,color_temperature"
            />
            <ProFormSelect
              name="function_codes"
              label="功能点"
              fieldProps={{ mode: "tags", tokenSeparators: [","] }}
              placeholder="如 turn_on,turn_off,set_mode"
            />
            <ProFormSelect
              name="event_codes"
              label="事件定义"
              fieldProps={{ mode: "tags", tokenSeparators: [","] }}
              placeholder="如 alarm,offline,low_battery"
            />
            <ProFormTextArea name="description" label="模型说明" />
          </DrawerForm>,
        ]}
        locale={{
          emptyText: modelsQuery.isLoading ? "设备模型加载中" : <Empty description="当前工作空间暂无设备模型定义" />,
        }}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: modelsQuery.data?.total ?? 0,
          position: ["bottomRight"],
          showSizeChanger: true,
          onChange: (current, pageSize) => {
            setPagination({ current, pageSize });
          },
        }}
        columns={[
          {
            title: "模型名称",
            dataIndex: "name",
            width: 180,
            render: (_, record) => (
              <HorizontalText value={record.name} strong maxWidth={160} />
            ),
          },
          {
            title: "模型编码",
            dataIndex: "model_code",
            width: 180,
            render: (_, record) => (
              <HorizontalText value={record.model_code} maxWidth={160} copyable />
            ),
          },
          {
            title: "设备分类",
            dataIndex: "category",
            width: 140,
            render: (_, record) => (
              <Tag>{categoryLabelMap[record.category] ?? record.category}</Tag>
            ),
          },
          {
            title: "属性定义",
            dataIndex: "property_codes",
            width: 260,
            render: (_, record) => (
              <Space size={[6, 6]} wrap>
                {record.property_codes.map((item) => (
                  <Tag key={item}>{item}</Tag>
                ))}
              </Space>
            ),
          },
          {
            title: "功能点",
            dataIndex: "function_codes",
            width: 240,
            render: (_, record) => (
              <Space size={[6, 6]} wrap>
                {record.function_codes.map((item) => (
                  <Tag color="blue" key={item}>
                    {item}
                  </Tag>
                ))}
              </Space>
            ),
          },
          {
            title: "事件定义",
            dataIndex: "event_codes",
            width: 220,
            render: (_, record) => (
              <Space size={[6, 6]} wrap>
                {record.event_codes.map((item) => (
                  <Tag color="purple" key={item}>
                    {item}
                  </Tag>
                ))}
              </Space>
            ),
          },
          {
            title: "绑定设备",
            dataIndex: "bound_device_count",
            width: 120,
          },
          {
            title: "说明",
            dataIndex: "description",
            width: 240,
            render: (_, record) => (
              <HorizontalText value={record.description} maxWidth={220} />
            ),
          },
          {
            title: "操作",
            key: "option",
            width: 180,
            fixed: "right",
            render: (_, record) => [
              <DrawerForm<DeviceModelPayload>
                key={`edit-${record.id}`}
                title="编辑设备模型"
                width={520}
                trigger={<Button type="link" disabled={!canManageDevices}>编辑</Button>}
                initialValues={{
                  name: record.name,
                  model_code: record.model_code,
                  category: record.category,
                  property_codes: record.property_codes,
                  function_codes: record.function_codes,
                  event_codes: record.event_codes,
                  description: record.description,
                }}
                onFinish={async (values) => {
                  await updateMutation.mutateAsync({
                    modelId: record.id,
                    payload: values,
                  });
                  return true;
                }}
              >
                <ProFormText
                  name="name"
                  label="模型名称"
                  rules={[{ required: true, message: "请输入模型名称" }]}
                />
                <ProFormText
                  name="model_code"
                  label="模型编码"
                  rules={[{ required: true, message: "请输入模型编码" }]}
                />
                <ProFormSelect
                  name="category"
                  label="设备分类"
                  rules={[{ required: true, message: "请选择设备分类" }]}
                  options={categoryOptions}
                />
                <ProFormSelect
                  name="property_codes"
                  label="属性定义"
                  fieldProps={{ mode: "tags", tokenSeparators: [","] }}
                />
                <ProFormSelect
                  name="function_codes"
                  label="功能点"
                  fieldProps={{ mode: "tags", tokenSeparators: [","] }}
                />
                <ProFormSelect
                  name="event_codes"
                  label="事件定义"
                  fieldProps={{ mode: "tags", tokenSeparators: [","] }}
                />
                <ProFormTextArea name="description" label="模型说明" />
              </DrawerForm>,
              <Popconfirm
                key={`delete-${record.id}`}
                title="确定删除该设备模型吗？"
                onConfirm={() => deleteMutation.mutate(record.id)}
                disabled={!canManageDevices}
              >
                <Button type="link" danger disabled={!canManageDevices}>
                  删除
                </Button>
              </Popconfirm>,
            ],
          },
        ]}
      />
    </Space>
  );
}
